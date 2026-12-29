# CI with Jenkins

`Jenkinsfile` runs on a local Jenkins started from `ci/jenkins/`. The job checks out the local repository's `main` (mounted read-only at `/repo`), so it builds what is committed, not what is in the working tree.

## Run it

Needs Docker (Colima or Docker Desktop) and a password for the local admin user in `.env`:

```bash
echo "JENKINS_ADMIN_PASSWORD=$(openssl rand -hex 12)" >> .env
```

```bash
set -a; . ./.env; set +a; docker compose -f ci/jenkins/docker-compose.yml up -d --build
```

Jenkins comes up at http://127.0.0.1:8081 (user `admin`) with the `lexicon` pipeline already defined by Configuration as Code (`ci/jenkins/casc.yaml`). No setup wizard, no plugins to click through.

Trigger a build and wait for the result:

```bash
./ci/jenkins/run-build.sh
```

It prints the build's result and writes the console log to `ci-build-<n>.log`. The build's `reports/` directory is archived as a build artifact.

## Stages

| Stage | What it checks |
|---|---|
| Build | `go vet`, Go binaries, the API and worker Docker images |
| Unit tests | Go packages; worker unit tests |
| Fixtures | every fixture round-trips byte for byte; every file in `fixtures/invalid` is rejected |
| Databases | MySQL 8.4 and pgvector containers on the `lexicon-ci` network (`ci/compose.ci.yml`), then migrations |
| Integration | store tests against MySQL (incremental imports, concurrency, leases, superseded results, export gates); the API started inside the build and the worker's index test against it |
| Determinism | `ci/determinism.sh`: re-import writes nothing, two draft exports are byte-identical, an incomplete release export is refused with a report |
| Validation report | validator output over the fixtures, plus the refused export's report, archived |

The databases and built images are removed after every build.

## Notes

- Jenkins runs as root in its container so the pipeline can use the host's Docker socket. Fine on a laptop; not a setup for a shared server.
- Jenkins listens on 8080 inside its own container, so the API under test runs on 18080 there.
- Passing runs are kept in `results/ci/`: the first on `91776df`, the latest on `d856546`. Jenkins takes its node offline when the Docker VM has under about 1 GB free, which happened once on this laptop.
- GitHub Actions (`.github/workflows/ci.yml`) covers these on every pull request and push to `main`, against the README's quick-start stack, plus the translation-check action's self-test. It does not build the validation report.
- The build makes the API and worker images and pulls MySQL, pgvector, Go and Python images: allow about 4 GB of free Docker disk.
