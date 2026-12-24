# SPDX-License-Identifier: MIT
# sparkplugb-interop adapter for Eclipse Tahu (Java, EPL-2.0).
#
# Build from the repository root:
#   docker build -f adapters/tahu/Dockerfile -t ghcr.io/otfabric/sparkplugb-interop-tahu:dev .
#
# Pins are mirrored in versions.yaml (scripts/check-versions.sh checks them).

# Where the base images come from. They are pinned by digest, so a mirror of
# Docker Hub serves exactly the same images.
ARG BASE_REGISTRY=docker.io/library
# maven:3.9.16-eclipse-temurin-21-noble, multi-arch index (linux/amd64 and linux/arm64).
ARG MAVEN_DIGEST=sha256:99e61abcff91a9b1333463bd8451fb18495d6eba9250ac66a338b518f8278320
# eclipse-temurin:21.0.12.1_1-jre-noble, multi-arch index (linux/amd64 and linux/arm64).
ARG JRE_DIGEST=sha256:cd35bb33859641c5374415826a5951845104093eaa401cbe9d3d9023444f1c13

FROM ${BASE_REGISTRY}/maven:3.9.16-eclipse-temurin-21-noble@${MAVEN_DIGEST} AS build

# The upstream release, from Maven Central; dependencies.sha256 pins every jar.
ARG TAHU_VERSION=1.0.21
# The plugin that resolves the dependencies, by full coordinate: the prefix
# "dependency:" makes Maven download the plugin group metadata from Maven
# Central first, and when that download fails it reports only "No plugin found
# for prefix 'dependency'". Same version as pom.xml and versions.yaml
# (tahu.build_plugin); scripts/check-versions.sh checks all three.
ARG DEPENDENCY_PLUGIN=org.apache.maven.plugins:maven-dependency-plugin:3.8.1

WORKDIR /src
COPY adapters/tahu/pom.xml adapters/tahu/settings.xml adapters/tahu/dependencies.sha256 /src/
# Maven verifies the repository checksums (--strict-checksums); the resolved
# runtime jars must then match dependencies.sha256 exactly.
# Maven Central is reached through Google's mirror of it (settings.xml): from
# CI runners Maven Central itself answers 429 Too Many Requests to every
# attempt, for longer than the retries below last (nightly CI, 2026-12-03 to
# 2026-12-23).
# A download can still fail now and then (a stalled connection). Maven retries
# a 429 or 503 by itself (retryHandler); a timeout or a refused connection it
# does not retry, so the whole resolution runs up to three times. The local
# repository keeps what was already verified, and Maven does not cache transfer
# errors, so a rerun fetches only what is missing. --no-transfer-progress
# instead of -q keeps Maven's warnings about failed transfers in the build log.
RUN set -eu; \
    grep -q "<tahu.version>${TAHU_VERSION}</tahu.version>" pom.xml; \
    for attempt in 1 2 3; do \
        if mvn -B -s settings.xml --no-transfer-progress --strict-checksums -Dmaven.repo.local=/m2 \
            -Daether.connector.requestTimeout=120000 \
            -Daether.connector.http.retryHandler.count=5 \
            "${DEPENDENCY_PLUGIN}:go-offline" "${DEPENDENCY_PLUGIN}:copy-dependencies" \
            -DincludeScope=runtime -DoutputDirectory=/src/target/lib; then \
            break; \
        fi; \
        if [ "${attempt}" -eq 3 ]; then echo "Maven dependency resolution failed 3 times" >&2; exit 1; fi; \
        echo "Maven dependency resolution failed (attempt ${attempt}), retrying in 30 s" >&2; \
        sleep 30; \
    done
COPY adapters/tahu/src /src/src
RUN set -eu; \
    mvn -B -q -o -s settings.xml --strict-checksums -Dmaven.repo.local=/m2 package; \
    (cd target/lib && sha256sum *.jar | sort -k2) > /tmp/resolved.sha256; \
    if ! diff -u dependencies.sha256 /tmp/resolved.sha256; then \
        echo "resolved jars differ from adapters/tahu/dependencies.sha256" >&2; exit 1; \
    fi; \
    mkdir -p /out/lib /out/licenses; \
    cp target/lib/*.jar target/sparkplugb-interop-tahu.jar /out/lib/; \
    for jar in target/lib/*.jar; do \
        name=$(basename "${jar}" .jar); \
        mkdir -p "/tmp/x/${name}"; \
        (cd "/tmp/x/${name}" && jar xf "/src/${jar}" META-INF 2>/dev/null || true); \
        found=$(find "/tmp/x/${name}/META-INF" -maxdepth 2 -type f \
            \( -iname 'LICENSE*' -o -iname 'NOTICE*' -o -iname 'LICENCE*' \) 2>/dev/null || true); \
        if [ -n "${found}" ]; then mkdir -p "/out/licenses/${name}"; cp ${found} "/out/licenses/${name}/"; fi; \
        echo "${name}" >> /out/licenses/BUNDLED-MODULES.txt; \
    done

FROM ${BASE_REGISTRY}/eclipse-temurin:21.0.12.1_1-jre-noble@${JRE_DIGEST} AS runtime

ARG ADAPTER_VERSION=dev
ARG TAHU_VERSION=1.0.21

RUN useradd --uid 10001 --no-create-home --shell /usr/sbin/nologin interop \
    && mkdir -p /run/sparkplugb-interop \
    && chown interop /run/sparkplugb-interop

COPY --from=build /out/lib /opt/sparkplugb-interop/lib
COPY --from=build /out/licenses /licenses
COPY LICENSE /licenses/sparkplugb-interop/LICENSE
COPY adapters/tahu/THIRD_PARTY_NOTICES.md /licenses/THIRD_PARTY_NOTICES.md
COPY adapters/tahu/logback.xml /opt/sparkplugb-interop/logback.xml
COPY fixtures/ /fixtures/
RUN printf '%s\n' '#!/bin/sh' \
        'exec java -XX:+UseSerialGC -XX:TieredStopAtLevel=1 -Xss512k -XX:-UsePerfData \' \
        '    -Dlogback.configurationFile=/opt/sparkplugb-interop/logback.xml \' \
        '    -cp "/opt/sparkplugb-interop/lib/*" org.otfabric.sparkplugbinterop.tahu.Main "$@"' \
        > /usr/local/bin/sparkplugb-interop \
    && chmod 0755 /usr/local/bin/sparkplugb-interop

ENV SPARKPLUGB_INTEROP_ADAPTER_VERSION=${ADAPTER_VERSION} \
    SPARKPLUGB_INTEROP_UPSTREAM_VERSION=${TAHU_VERSION}

LABEL org.opencontainers.image.source="https://github.com/otfabric/sparkplugb-interop" \
      org.opencontainers.image.title="sparkplugb-interop-tahu" \
      org.opencontainers.image.description="Eclipse Tahu Sparkplug B edge node and host application for sparkplugb-interop" \
      org.opencontainers.image.licenses="MIT AND EPL-2.0" \
      org.opencontainers.image.version="${ADAPTER_VERSION}"

HEALTHCHECK --interval=2s --timeout=2s --retries=15 --start-period=20s \
    CMD ["test", "-f", "/run/sparkplugb-interop/ready"]

USER 10001

ENTRYPOINT ["sparkplugb-interop"]
CMD ["edge"]
