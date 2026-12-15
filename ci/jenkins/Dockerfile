# Local Jenkins for running the lexicon pipeline. Controller only; builds
# run on the built-in node with Go, uv and the Docker CLI available.
FROM jenkins/jenkins:2.580.3-lts-jdk21
USER root
COPY --from=docker:29.5.2-cli /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker:29.5.2-cli /usr/local/libexec/docker/cli-plugins/docker-compose /usr/local/libexec/docker/cli-plugins/docker-compose
COPY --from=golang:1.27.5-trixie /usr/local/go /usr/local/go
COPY --from=ghcr.io/astral-sh/uv:0.12.13 /uv /usr/local/bin/uv
ENV PATH=/usr/local/go/bin:$PATH
COPY plugins.txt /usr/share/jenkins/ref/plugins.txt
RUN jenkins-plugin-cli --plugin-file /usr/share/jenkins/ref/plugins.txt
COPY casc.yaml /var/jenkins_home/casc.yaml
ENV CASC_JENKINS_CONFIG=/var/jenkins_home/casc.yaml \
    JAVA_OPTS="-Djenkins.install.runSetupWizard=false -Dhudson.plugins.git.GitSCM.ALLOW_LOCAL_CHECKOUT=true"
