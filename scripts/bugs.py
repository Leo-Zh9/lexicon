"""Rewrites the "Bugs found" table from findings/bugs.json and each report's
live state on GitHub. Standard library only; needs GITHUB_TOKEN or GH_TOKEN
(or a logged-in gh).

    python3 scripts/bugs.py

Status, first match wins:
  Closed by me          the reporter closed it
  Fixed                 closed as completed, a closing pull request merged,
                        or every cited string corrected on the default branch
  Closed, not planned   closed as not planned or duplicate
  Fix in progress       an open pull request references the issue
  Triaged               a label, assignee or milestone was set
  Maintainer replied    a comment from anyone other than the reporter
  Awaiting response     none of the above

Strings already corrected upstream are counted from findings/cited/, the
strings each report cites, by reading the same messages on the project's
default branch.
"""

import json
import os
import re
import subprocess
import urllib.error
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
REPORTER = "Leo-Zh9"
QUERY = """query($owner:String!,$name:String!,$number:Int!){repository(owner:$owner,name:$name){issue(number:$number){
 url state stateReason closedAt
 labels(first:1){totalCount} assignees(first:1){totalCount} milestone{title}
 closedByPullRequestsReferences(first:20,includeClosedPrs:true){nodes{merged state}}
 timelineItems(last:100,itemTypes:[ISSUE_COMMENT,LABELED_EVENT,ASSIGNED_EVENT,MILESTONED_EVENT,CROSS_REFERENCED_EVENT,CLOSED_EVENT,REFERENCED_EVENT]){nodes{
  __typename
  ... on IssueComment{createdAt author{login __typename}}
  ... on LabeledEvent{createdAt actor{login __typename}}
  ... on AssignedEvent{createdAt actor{login __typename}}
  ... on MilestonedEvent{createdAt actor{login __typename}}
  ... on ClosedEvent{createdAt actor{login __typename}}
  ... on ReferencedEvent{createdAt actor{login __typename}}
  ... on CrossReferencedEvent{createdAt actor{login __typename} source{__typename ... on PullRequest{state merged}}}
 }}}}}"""
MARK = re.compile(r"%L?[0-9]+")
LOOKALIKE = re.compile(r"%\s[0-9n]|[0-9]%|٪|\$[0-9]")
TAG = re.compile(r"<(b|i|u|strong|em|a|span|p)\b", re.I)


def token():
    t = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    return t or subprocess.run(["gh", "auth", "token"], capture_output=True, text=True, check=True).stdout.strip()


def graphql(variables):
    req = urllib.request.Request("https://api.github.com/graphql", method="POST",
                                 data=json.dumps({"query": QUERY, "variables": variables}).encode(),
                                 headers={"Authorization": f"bearer {token()}", "Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=30) as r:
        out = json.load(r)
    if out.get("errors"):
        raise RuntimeError(out["errors"])
    return out["data"]["repository"]["issue"]


def fetch(repo, branch, path):
    url = f"https://raw.githubusercontent.com/{repo}/{branch}/{path}"
    try:
        with urllib.request.urlopen(url, timeout=60) as r:
            return r.read()
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise


def messages(data):
    out = {}
    for ctx in ET.fromstring(data).iter("context"):
        name = ctx.findtext("name") or ""
        for m in ctx.iter("message"):
            t = m.find("translation")
            if t is None or t.get("type") in ("obsolete", "vanished"):
                continue
            nf = t.findall("numerusform")
            forms = ["".join(f.itertext()) for f in nf] if nf else ["".join(t.itertext())]
            out[(name, m.findtext("source") or "", m.findtext("comment") or "")] = forms
    return out


def corrected(c, forms):
    """True when a changed translation now keeps the source's markers and
    balances its tags."""
    if forms == c["forms"] or not any(f.strip() for f in forms):
        return False
    src = c["source"]
    for f in forms:
        if not set(MARK.findall(src)) <= set(MARK.findall(f)):
            return False
        if "%n" in src and "%n" not in f and "%Ln" not in f:
            return False
        if LOOKALIKE.search(f) and not LOOKALIKE.search(src):
            return False
        for tag in {t.lower() for t in TAG.findall(src)}:
            if len(re.findall(rf"<{tag}\b", f, re.I)) != len(re.findall(rf"</{tag}>", f, re.I)):
                return False
    return True


def upstream(bug):
    """How many cited strings are corrected or gone on the default branch."""
    path = ROOT / "findings" / "cited" / f"{bug['target']}.json"
    if not path.exists():
        return None
    cited = json.loads(path.read_text())
    files = {}
    fixed = 0
    for c in cited:
        if c["path"] not in files:
            data = fetch(bug["repo"], bug["branch"], c["path"])
            files[c["path"]] = messages(data) if data else {}
        now = files[c["path"]].get((c["context"], c["source"], c["comment"]))
        if now is None or corrected(c, now):
            fixed += 1
    return fixed, len(cited)


def outside(node):
    who = node.get("author") or node.get("actor") or {}
    return who.get("login") not in (None, REPORTER) and who.get("__typename") != "Bot"


def status(bug):
    owner, name = bug["repo"].split("/")
    issue = graphql({"owner": owner, "name": name, "number": bug["number"]})
    nodes = issue["timelineItems"]["nodes"]
    prs = issue["closedByPullRequestsReferences"]["nodes"]
    refs = [n["source"] for n in nodes if n["__typename"] == "CrossReferencedEvent" and n["source"].get("__typename") == "PullRequest"]
    up = upstream(bug)
    last = max((n["createdAt"] for n in nodes if outside(n)), default=None)
    closer = next((n.get("actor") or {} for n in reversed(nodes) if n["__typename"] == "ClosedEvent"), {})
    if issue["state"] == "CLOSED" and closer.get("login") == REPORTER:
        s = "Closed by me"
    elif issue["state"] == "CLOSED" and issue["stateReason"] in ("NOT_PLANNED", "DUPLICATE"):
        s = "Closed, not planned"
    elif (issue["state"] == "CLOSED" and issue["stateReason"] == "COMPLETED") or any(p["merged"] for p in prs) or (up and up[0] == up[1]):
        s = "Fixed"
    elif any(p["state"] == "OPEN" for p in prs + refs):
        s = "Fix in progress"
    elif issue["labels"]["totalCount"] or issue["assignees"]["totalCount"] or issue["milestone"]:
        s = "Triaged"
    elif any(n["__typename"] == "IssueComment" and outside(n) for n in nodes):
        s = "Maintainer replied"
    else:
        s = "Awaiting response"
    if up and 0 < up[0] < up[1]:
        s += f" ({up[0]} of {up[1]} strings fixed upstream)"
    return issue["url"], s, (last or "")[:10] or "none yet"


def main():
    bugs = json.loads((ROOT / "findings" / "bugs.json").read_text())
    rows = ["| Project | Bug | Link | Filed | Status | Last activity |", "|---|---|---|---|---|---|"]
    for b in bugs:
        url, s, last = status(b)
        rows.append(f"| {b['project']} | {b['description']} | [{b['repo']}#{b['number']}]({url}) | {b['filed']} | {s} | {last} |")
        print(f"{b['repo']}#{b['number']}: {s}, last outside activity {last}")
    table = "\n".join(rows)
    for f in ("README.md", "docs/EVIDENCE.md"):
        p = ROOT / f
        text = p.read_text()
        new = re.sub(r"<!-- bugs:start -->.*?<!-- bugs:end -->", lambda _: f"<!-- bugs:start -->\n{table}\n<!-- bugs:end -->", text, flags=re.S)
        if new != text:
            p.write_text(new)


if __name__ == "__main__":
    main()
