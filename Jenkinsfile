// Runs in the local Jenkins from ci/jenkins (see docs/ci.md). Databases are
// started per build on the lexicon-ci network and removed afterwards.

// bash with pipefail, so a failing command piped into tee fails the step.
def bash(String script) { sh("#!/bin/bash\nset -euo pipefail\n" + script) }

pipeline {
  agent any
  options { timestamps(); timeout(time: 30, unit: 'MINUTES'); disableConcurrentBuilds() }
  environment {
    GOFLAGS = '-mod=readonly'
    GOCACHE = "${WORKSPACE}/.cache/go-build"
    GOMODCACHE = "${WORKSPACE}/.cache/go-mod"
    UV_CACHE_DIR = "${WORKSPACE}/.cache/uv"
    MYSQL_DSN = 'lexicon:lexicon@tcp(ci-mysql:3306)/lexicon'
    POSTGRES_DSN = 'postgres://lexicon:lexicon@ci-postgres:5432/lexicon_tm?sslmode=disable'
    LEXICON_TEST_MYSQL = 'root:lexicon-root@tcp(ci-mysql:3306)/'
    WORKER_TOKEN = 'ci-token'
    CI_DB = 'docker compose -f ci/compose.ci.yml'
  }
  stages {
    stage('Build') {
      steps {
        bash 'mkdir -p reports && go version && go vet ./... && go build -o bin/ ./cmd/...'
        bash 'docker build -q -t lexicon-api:ci . && docker build -q -t lexicon-worker:ci worker'
      }
    }
    stage('Unit tests') {
      parallel {
        stage('Go') { steps { bash 'go test ./... 2>&1 | tee reports/go-unit.txt' } }
        stage('Python') { steps { bash 'cd worker && uv sync --frozen --python 3.12 && uv run pytest -q tests 2>&1 | tee ../reports/py-unit.txt' } }
      }
    }
    stage('Fixtures') {
      steps {
        bash './bin/lexicon roundtrip fixtures/ts/*.ts fixtures/xliff/*.xliff | tee reports/roundtrip.txt'
        bash '''for f in fixtures/invalid/*; do if ./bin/lexicon roundtrip "$f"; then echo "accepted $f"; exit 1; fi; done | tee reports/rejected.txt'''
      }
    }
    stage('Databases') {
      steps {
        bash '$CI_DB up -d --wait'
        bash './bin/api migrate'
      }
    }
    stage('Integration') {
      steps {
        bash 'go test -tags integration -count=1 ./... 2>&1 | tee reports/go-integration.txt'
        bash '''
          # Keep Jenkins from killing the API when this step ends.
          JENKINS_NODE_COOKIE=dontKillMe WEB_DIR=web LISTEN_ADDR=127.0.0.1:18080 ./bin/api serve > reports/api.log 2>&1 &
          echo $! > api.pid
          for i in $(seq 1 30); do curl -sf http://127.0.0.1:18080/readyz && break; sleep 1; done
        '''
        bash 'cd worker && LEXICON_IT=1 API_URL=http://127.0.0.1:18080 POSTGRES_DSN=postgresql://lexicon:lexicon@ci-postgres:5432/lexicon_tm uv run pytest -q tests/test_integration.py 2>&1 | tee ../reports/py-integration.txt'
      }
    }
    stage('Determinism') {
      steps { bash 'API=http://127.0.0.1:18080 ci/determinism.sh | tee reports/determinism.txt' }
    }
    stage('Validation report') {
      steps {
        bash '''
          ./bin/lexicon validate -json fixtures/ts/*.ts fixtures/xliff/*.xliff > reports/validation-fixtures.jsonl || true
          ./bin/lexicon validate fixtures/ts/*.ts fixtures/xliff/*.xliff | tee reports/validation-summary.txt
          cp release-report.json reports/ 2>/dev/null || true
        '''
      }
    }
  }
  post {
    always {
      sh 'kill $(cat api.pid 2>/dev/null) 2>/dev/null || true; $CI_DB down -v || true'
      // Images built for the check are not kept; disk on a laptop VM is tight.
      sh 'docker image rm -f lexicon-api:ci lexicon-worker:ci || true; docker builder prune -af || true'
      archiveArtifacts artifacts: 'reports/**', allowEmptyArchive: true
    }
  }
}
