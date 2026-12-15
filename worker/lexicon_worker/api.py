"""Client for the API's worker endpoints."""

import httpx


class LeaseLost(Exception):
    """The job's lease expired or was taken over; the result was not stored."""


class APIError(Exception):
    pass


class API:
    def __init__(self, base_url: str, token: str, timeout: float = 30):
        self.c = httpx.Client(base_url=base_url, headers={"X-Worker-Token": token}, timeout=timeout)

    def _post(self, path: str, body: dict) -> dict:
        r = self.c.post(path, json=body)
        if r.status_code == 409:
            raise LeaseLost(r.json().get("error", "conflict"))
        if r.status_code >= 400:
            raise APIError(f"{path}: {r.status_code} {r.text[:300]}")
        return r.json()

    def _get(self, path: str, **params) -> dict:
        r = self.c.get(path, params=params)
        if r.status_code >= 400:
            raise APIError(f"{path}: {r.status_code} {r.text[:300]}")
        return r.json()

    def claim(self, worker: str, limit: int, lease_seconds: int) -> list[dict]:
        return self._post("/internal/jobs/claim", {"worker": worker, "limit": limit, "lease_seconds": lease_seconds})["jobs"]

    def heartbeat(self, job_id: int, token: str, lease_seconds: int) -> None:
        self._post(f"/internal/jobs/{job_id}/heartbeat", {"token": token, "lease_seconds": lease_seconds})

    def result(self, job_id: int, token: str, result: dict) -> dict:
        return self._post(f"/internal/jobs/{job_id}/result", {"token": token, **result})

    def fail(self, job_id: int, token: str, kind: str, error: str) -> str:
        return self._post(f"/internal/jobs/{job_id}/fail", {"token": token, "kind": kind, "error": error[:2000]})["status"]

    def outbox(self, after: int, limit: int = 200) -> list[dict]:
        return self._get("/internal/outbox", after=after, limit=limit)["events"]

    def ack(self, consumer: str, last_event_id: int) -> None:
        self._post("/internal/outbox/ack", {"consumer": consumer, "last_event_id": last_event_id})

    def approved(self, after: int, limit: int = 1000) -> list[dict]:
        return self._get("/internal/tm/approved", after=after, limit=limit)["entries"]

    def still_approved(self, ids: list[int]) -> set[int]:
        if not ids:
            return set()
        return set(self._post("/internal/tm/verify", {"ids": ids})["approved"])
