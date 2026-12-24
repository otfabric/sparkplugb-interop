# sparkplugb-interop Releases

## How a release is made

1. Write the notes of the version below and set `interop_version` in `versions.yaml` to it, in the same change. `make validate` (and CI) fails when RELEASE.md has no notes for `interop_version`.
2. `make ci` on the commit to release.
3. Run the `Release` workflow on `main` from the Actions tab and pick the bump (`patch` by default, `minor` or `major`) that gives `vX.Y.Z`, or push the tag `vX.Y.Z` yourself. The release workflow runs one job on an amd64 runner and one on an arm64 runner: each validates (including the notes of the tag), builds every image natively with `ADAPTER_VERSION` set to the tag, runs the smoke and cross-stack self-tests on those images and pushes exactly them to GHCR as `<image>:vX.Y.Z-amd64` and `-arm64`. A last job joins the two into the multi-arch `<image>:vX.Y.Z` and creates the GitHub release with `manifest.json` (upstream versions, the digests of the multi-arch images and the pinned brokers) and `checksums.txt`.
4. Consumers pin the digests from `manifest.json`.

The notes are the body of the GitHub release, followed by the image digests:
everything after the heading `## vX.Y.Z` up to the next line that is exactly
`---` (`scripts/release-notes.sh vX.Y.Z` prints it). This is the format of
every otfabric repository, so: one section per version, newest first, each
ending with a `---` line, and no `---` line inside a section.

Tags are immutable. A fix is a new version.

The `sparkplugb-interop-otfabric` image is not part of these releases. It has its own
manual workflow and no releases (`own/go-sparkplugb/README.md`).

| What changed | Version |
|--------------|---------|
| Contract or fixture format changed incompatibly | major |
| New operation, event, fixture, adapter or document field | minor |
| Upstream pin, broker pin, base image or bug fix with unchanged contract | patch |

---

## v0.4.5

**Date:** 2026-12-24
**Previous release:** v0.4.4

### Fixed

- **The Eclipse Tahu image is built through Google's mirror of Maven Central** (`adapters/tahu/settings.xml`, as the dnp3c image of dnp3-interop). From CI runners Maven Central answers 429 Too Many Requests to every attempt, which failed a nightly job after all its retries on seven nights between 2026-12-03 and 2026-12-23. Every artifact is still checked against the checksum published with it, and the runtime jars against `dependencies.sha256`, so the image contains the same jars.

### Changed

- **SparkplugNet 1.6.0 to 1.6.2** (protobuf-net 3.4.51). Its host takes an NDEATH whose `bdSeq` metric has no datatype again, as srad sends it (reported from this harness as [SparkplugNet#136](https://github.com/SeppPenner/SparkplugNet/issues/136), fixed by [#137](https://github.com/SeppPenner/SparkplugNet/pull/137) in 1.6.1), so the entry of `tests/known-bugs.tsv` is gone and those steps pass. The adapter's code does not change.
- **HiveMQ Community Edition 2026.5 to 2026.6** as the broker of the self-tests; the result is the same.
- The base images `debian:trixie-slim`, `node:22-trixie-slim`, `python:3.13-slim-trixie` and the .NET 10.0 SDK and runtime are pinned to their current digests.
- **`sparkplughost` on Go 1.26:** the adapter's `go.mod` declares `go 1.26.0` (was `go 1.25.11`), the organisation's minimum since otfabric/engineering policy 1.9, and its image is built with `golang:1.27.2-trixie` (was `golang:1.25.14-trixie`), by digest, the base image `own/go-sparkplugb` already uses; `versions.yaml`, the candidate build of `scripts/candidate.sh` and the adapter's THIRD_PARTY_NOTICES.md follow. The sparkplughost pin (v0.4.0), the overlay and the adapter's code do not change. The binary runs with the Go 1.26 defaults of `GODEBUG` instead of those of Go 1.25; the adapter accepts only `tcp://` brokers, so the new TLS defaults do not apply, and its broker URLs (host names, IPv4, IPv6) parse as before. The adapter and overlay tests in the image build and the smoke test pass.
- The engineering policy pin moves to otfabric/engineering policy 1.9.
- `own/go-sparkplugb` (not in this release) builds against go-sparkplugb v0.17.0 locally.

The contract and the fixtures do not change; Tahu, pysparkplug, srad, tahu-js, sparkplughost, Mosquitto, EMQX and NanoMQ stay at the pins of v0.4.4.

---

## v0.4.4

**Date:** 2026-12-01
**Previous release:** v0.4.3

### Fixed

- **The Eclipse Tahu image no longer fails to build when a Maven Central download fails** ([#35](https://github.com/otfabric/sparkplugb-interop/pull/35)). The build ran `dependency:go-offline` by prefix, and a failed download of the plugin group metadata ended it after about 300 s with only "No plugin found for prefix 'dependency'" (scheduled CI, 2026-11-17 and 2026-11-29). It now runs `org.apache.maven.plugins:maven-dependency-plugin:3.8.1` by full coordinate, the version pom.xml pins, recorded as `tahu.build_plugin` in versions.yaml and checked against the Dockerfile and pom.xml by `scripts/check-versions.sh`; Maven retries a 429 or 503 up to five times with a 120 s request timeout, the online resolution runs up to three times, and failed transfers are logged (`--no-transfer-progress` instead of `-q`). The repository checksums and `dependencies.sha256` are verified as before, so the image contains the same jars.

### Changed

- The engineering policy pin moves to otfabric/engineering policy 1.7 ([#37](https://github.com/otfabric/sparkplugb-interop/pull/37)). `own/go-sparkplugb` starts from go-sparkplugb v0.9.0 for local work ([#36](https://github.com/otfabric/sparkplugb-interop/pull/36)); its image is not part of these releases.

The contract, the fixtures, the upstream versions and the broker pins do not change.

---

## v0.4.3

**Date:** 2026-11-29
**Previous release:** v0.4.2

### Changed

- **`srad` on srad 0.7.0** (was 0.5.0; srad-eon 0.6.0, srad-client-rumqtt 0.5.0, now a dependency of its own, on rumqttc 0.25.1 with rustls 0.23 and aws-lc-rs). The adapter follows the API of 0.6.0 and 0.7.0: typed `ClientError`, deferred payload decoding, `disconnect_with_will`. These had made the candidate tests of 0.6.0 and 0.7.0 fail.
- **`srad` edge declares `rebirthCommand`, the `rebirth` call and `primaryHost`:** srad 0.6.0 answers an NCMD `Node Control/Rebirth` itself, keeping `bdSeq`, and with `--primary-host` waits for the host's STATE before its births, and on an offline STATE publishes NDEATH and connects anew.
- srad 0.6.0 encodes negative Int8 and Int16 sign-extended, as Tahu and SparkplugNet do ([srad#46](https://github.com/dpazj/srad/issues/46), fixed by [#47](https://github.com/dpazj/srad/pull/47)), and reads UInt32 from either protobuf field. The Tahu and tahu-js UInt32 entries against the srad host are gone, and `srad` joins the edges of the pysparkplug host's Int8/Int16 entry (a specification ambiguity: pysparkplug reads the width-sized form only).
- **Self-test:** after a rebirth whose DBIRTHs come in another device order, which the contract allows, later steps compare against what the host saw instead of the fixture order (srad is the first edge to rebirth in another order). On a clean stop, further NDEATHs with the `bdSeq` of the birth are accepted: srad 0.6.0 and later publish NDEATH and then close the connection so that the broker publishes the will as well.
- The srad entry for NanoMQ's late will is gone: srad 0.6.0 and later send no MQTT DISCONNECT on a clean stop.

### Known upstream bugs

- Reported: the SparkplugNet 1.6.0 host drops an NDEATH whose `bdSeq` metric has no datatype, as srad sends it ([SparkplugNet#136](https://github.com/SeppPenner/SparkplugNet/issues/136), proposed fix [#137](https://github.com/SeppPenner/SparkplugNet/pull/137), tracked in [#32](https://github.com/otfabric/sparkplugb-interop/issues/32)).

The contract and the fixtures do not change.

---

## v0.4.2

**Date:** 2026-11-29
**Previous release:** v0.4.1

### Changed

- **`sparkplugnet` on SparkplugNet 1.6.0** (was 1.4.1; protobuf-net 3.4.40, Microsoft.Extensions 11.0.0). SparkplugNet 1.5.0 fixed the six findings of this adapter: dead nodes and devices go offline ([SparkplugNet#126](https://github.com/SeppPenner/SparkplugNet/issues/126)), device writes and alias-addressed writes are applied ([#114](https://github.com/SeppPenner/SparkplugNet/issues/114)), metric properties reach the host ([#127](https://github.com/SeppPenner/SparkplugNet/issues/127)), definitions carry no `template_ref` ([#128](https://github.com/SeppPenner/SparkplugNet/issues/128)), UInt32 is read from either field ([#129](https://github.com/SeppPenner/SparkplugNet/issues/129)), and Int8 and Int16 are read in both forms ([#125](https://github.com/SeppPenner/SparkplugNet/issues/125)); commands carry no `seq`. Their entries are gone from `tests/known-bugs.tsv`, and `sparkplugnet` is no longer a peer of the Tahu and tahu-js UInt32 entries.
- **`sparkplugnet` edge declares `rebirthCommand`:** the 1.6.0 edge answers an NCMD `Node Control/Rebirth` with NBIRTH and every DBIRTH, keeping `bdSeq`. The adapter looks up a command metric that the library hands over by alias without its name (a write without a datatype, as srad sends).
- Brokers: Eclipse Mosquitto 2.1.4 (was 2.1.2) and EMQX 6.3.3 (was 6.3.2). Base images: new digests of `debian:trixie-slim`, `eclipse-temurin:21.0.12.1_1-jre-noble`, `mcr.microsoft.com/dotnet/sdk:10.0` and `runtime:10.0`, `node:22-trixie-slim` and `python:3.13-slim-trixie`.

### Known upstream bugs

- New, found on SparkplugNet 1.6.0: its host writes `datatype` 0 into every command metric, which the pysparkplug edge (`NotImplementedError`, it disconnects) and the tahu-js edge (value `null`) cannot decode; `sparkplugnet` joins the peers of their datatype entries. Its host drops the data metrics of the pysparkplug edge, which carry a name and an alias where Sparkplug requires the alias only ([pysparkplug#23](https://github.com/matteosox/pysparkplug/issues/23)). With dead nodes now going offline, the SparkplugNet edge reaches the Tahu host's alias-reuse bug on a device birth, as srad does.

srad stays on 0.5.0: 0.6.0 and 0.7.0 fail their candidate test. The contract and the fixtures do not change.

---

## v0.4.1

**Date:** 2026-11-15
**Previous release:** v0.4.0

### Fixed

- **`sparkplughost`: a property key without a value is reported with `{"type": null, "value": null}`,** and a DataSet element past the last of the DataSet's types is reported as `null`, each with a line on stderr. Protobuf ties neither the number of property values to the number of keys nor the elements of a row to the types; the other fields of the metric and the message are reported as they arrived. A value without a key is not reported, as before.
- **`sparkplughost`: the host goes on with the next message when reporting one does not return normally;** the overlay logs it with its stack, and the adapter's lock of the datatypes is released either way.
- **`sparkplughost`: the image build runs the tests of the adapter and of the overlay** (`main_test.go`, `overlay/zz_interop_test.go`) before it builds.
- **Own stack (`own/go-sparkplugb`, not in a release): the host writes `rebirth-requested` again** for the rebirths the library requests on its own. The adapter read them from the library's log text, whose format changed in go-sparkplugb v0.6.0; it now takes them from the transport: an NCMD with `Node Control/Rebirth` true that no `request-rebirth` or `send-command` call published, with `unknown-node` when the host holds no birth of the edge node and `seq-gap` otherwise. A test with a transport without a broker covers both reasons and the two calls.

### Changed

- **`versions.yaml`: each implementation has `revision`, the upstream commit of its version, and `lock`, the lock file that pins its package and every dependency by hash.** `results.json` carries the `revision` of each implementation; `manifest.json` does not change. `scripts/check-versions.sh` fails on a missing or malformed `revision`, a `lock` that is not a file of the repository or does not pin the version, and a base image digest of `own/*/Dockerfile` that is not in its `own_implementations` entry, or the other way round. `scripts/test_check_versions.py` covers each case.
- CI, the release and the own-stack workflow install `jsonschema==4.26.0`, as does the container fallback of `make validate` and `make documents`.
- CONTRIBUTING.md says what the release workflow runs and that a moved pin moves `revision` too.

The contract, the fixtures, the upstream pins and the base images do not change. Container exit codes stay as the contract defines them; the organisation table is a separate decision.

---

## v0.4.0

**Date:** 2026-11-06
**Previous release:** v0.3.1

### Added

- **`own/go-sparkplugb/`** and the manual workflow **Own stack (go-sparkplugb)**: go-sparkplugb, OT Fabric's own stack, behind the container contract as an edge node (`edge.Node`) and as the primary host application (`host.App`), published as `ghcr.io/otfabric/sparkplugb-interop-otfabric:<go-sparkplugb version>` and `:latest` for others to test against. It is not an independent implementation (`upstream.independentEngine: false`) and not part of this or any release: `manifest.json` does not list it.
- **`ADAPTER_IMAGE_<adapter>`**: `scripts/smoke.sh` and `scripts/interop.sh` take an image from outside the release set (a `-` in the adapter name is a `_` in the variable).
- **`compose.yaml`**: a broker, a reference host and a reference edge node for local work, as in the other harnesses.

### Changed

- `results.json` takes `independent`, and for an image outside `versions.yaml` its licence and upstream name, from what the image says of itself.
- `scripts/interop.sh` runs only the pairings with an adapter whose `upstream.independentEngine` is `false`, when there is one among its adapters: the references were checked against each other already.
- The R1 check of CI also covers `compose.yaml`.
- **Contract 0.3:** the DBIRTHs of a rebirth, on an NCMD or on `call rebirth`, may come in any order, each device once, with `seq` 1, 2, ...; fixture order is required of the first births only. Sparkplug 3.0.0 asks a rebirth for "a complete BIRTH sequence" and fixes no order among the DBIRTHs. `scripts/interop.sh` checks that. Every reference adapter already meets 0.2, which is stricter, so none changes; a consumer that checks the order of a rebirth's DBIRTHs should stop.
- `tests/known-bugs.tsv`: the entries for the pysparkplug host on the scalars fixture and the Tahu host on the baseline fixture also apply with the `otfabric` edge, which shows the same behaviour as the edges already listed.

The reference adapters and the fixtures do not change.

---

## v0.3.1

**Date:** 2026-11-01
**Previous release:** v0.3.0

### Changed

- Upstream issues and proposed fixes are linked: `UPSTREAM.md` in the SparkplugNet, Tahu, pysparkplug and srad adapters, `docs/COMPATIBILITY.md`, and the evidence column of `tests/known-bugs.tsv`, which `results.json` carries. The adapters, the container contract and the fixtures do not change.

---

## v0.3.0

**Date:** 2026-11-01
**Previous release:** v0.2.2

### Added

- **Fixture `composite`:** integers inside the composite values of Sparkplug, DataSet cells, template parameters and members, and metric properties, at the limits of each type. Tahu, tahu-js and SparkplugNet run it as edges, Tahu, SparkplugNet and sparkplughost as hosts. pysparkplug has none of these values, and srad no DataSet: neither declares the fixture.
- **Contract 0.2:** `DataSet` and `Template` as datatypes, with object values, and `properties` on metrics, in fixtures and in `message` events (`docs/FIXTURES.md`, `docs/CONTAINER_CONTRACT.md`). Consumers that run every fixture of an edge meet one more, and must read object values.
- `make int-vectors` and `tests/int-vectors.tsv`: what each host makes of Int8 and Int16 wire values in both forms and in neither.
- Known bugs: the SparkplugNet host drops metric properties, the Tahu host leaves out an alias-addressed Template whose members carry no datatype.

### Changed

- The self-test compares documents with sorted keys.

### Documentation

- `docs/COMPATIBILITY.md`: the per-broker counts are from a run with the third update of `scalars` and with `composite`.

---

## v0.2.2

**Date:** 2026-10-31
**Previous release:** v0.2.1

### Changed

- **The Int8 and Int16 entries of `tests/known-bugs.tsv` are reclassified as specification ambiguity.** Sparkplug B 3.0.0 does not say how a negative value goes in `int_value`. The pairings that cannot work (the pysparkplug host with sign-extended edges, the SparkplugNet host with width-sized edges) stay recorded as known differences. No stack is labelled non-compliant for its form.
- **The `scalars` fixture has a third update** that takes Int8 and Int16 to -128 and -32768. Consumers that run every update of a fixture run one step more.

### Fixed

- `docs/COMPATIBILITY.md`: tahu-js does not read both forms, only the harness adapter does; sparkplughost does not decode these values, its adapter does. The table of what each stack encodes and decodes is new.

---

## v0.2.1

**Date:** 2026-10-31
**Previous release:** v0.2.0

### Changed

- Policy 1.2: build output in `bin/` and `release/`, and shared CI at v3.3.0.

---

## v0.2.0

**Date:** 2026-10-30

**Previous release:** v0.1.0

## Summary

Self-test results as the organisation's interop-result-v1.

## Changes

### Added

- **`reports/results.json`** ([interop-result-v1](schemas/interop-result-v1.schema.json)): `scripts/interop.sh` writes it when `REPORT_DIR` is set, with stable IDs `<fixture>.<step>`, the broker and the digests. `make interop-brokers` writes one per broker, under `$REPORT_DIR/<broker>/`. Only `pass` counts as passing; a run with no pass, or with a waiver that no longer reproduces, fails. Existing reports keep their shape. An intermittent entry that did not show is not listed as a waiver.
- **`tests/known-bugs.tsv`** has a ninth column, the evidence URL pinned to the upstream version.

---

## v0.1.0

**Date:** 2026-10-27

## Summary

First release: Sparkplug B 3.0.0 edge nodes and host applications of
independent implementations as multi-arch images with one container
contract, two fixtures, and pinned MQTT brokers to run them on.

## Changes

### Added

- Container contract 0.1 ([docs/CONTAINER_CONTRACT.md](docs/CONTAINER_CONTRACT.md)): `edge`, `host`, `call` over a control socket, `print-capabilities`, `print-fixture`, `version`; JSON Lines events, call result documents, fixed exit codes.
- Fixtures `baseline` (node with two devices, writable metrics, two updates) and `scalars` (all 14 scalar datatypes at their limits), with a JSON Schema and a validator for the cross-field rules.
- Adapter images: Eclipse Tahu 1.0.21 (Java, edge and host), pysparkplug 0.6.1 (Python, edge and host), SparkplugNet 1.4.1 (C#, edge and host), srad 0.5.0 (Rust, edge and host), Eclipse Tahu sparkplug-client 3.2.4 (JavaScript, edge) and sparkplughost v0.4.0 (Go, host). See [README.md](README.md).
- Broker pins: Eclipse Mosquitto, HiveMQ CE, EMQX and NanoMQ, by multi-arch digest in `versions.yaml` and `manifest.json`.
- Self-tests: `scripts/smoke.sh` (contract of one image) and `scripts/interop.sh` (every host against every edge, every fixture, any broker), with expectations computed from the fixture, and `tests/known-bugs.tsv` for verified upstream defects.
- Schemas for capability documents, call results and events; `make documents` validates every document the self-tests produce.
- CI natively on amd64 and arm64, the cross-stack self-test on every broker, and a tag-driven release to GHCR.
- Upstream candidates workflow, weekly and on demand: the latest release of every adapter library and broker against its pin, with a self-test of each newer one and a decision table (`make upstream`, `make candidate-<name>`).

### Upstream notes

The self-test passes on all four brokers with 0 failures. Verified upstream defects are listed in [tests/known-bugs.tsv](tests/known-bugs.tsv) and described in [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

### Not in this release

- Templates, DataSets, arrays and properties in fixtures.
- A choice of MQTT version (every adapter speaks MQTT 3.1.1 except srad, which speaks MQTT 5 only), TLS and broker authentication.
---
