# Compatibility

Which upstream versions the adapters are built on, what the reference stacks
were verified to do against each other on each broker, and what was found on
the way.

Everything here is about the reference stacks. It makes no statement about
any library that consumes the images.

## Pinned upstreams

The rule is the latest upstream release, also when it has a bug: the bug is
listed in [tests/known-bugs.tsv](../tests/known-bugs.tsv) and described
below, and the steps it explains count as known bugs instead of failures.

| Adapter | Upstream | Pinned | Pin | Engine |
|---------|----------|--------|-----|--------|
| `tahu` | [Eclipse Tahu](https://github.com/eclipse-tahu/tahu) | 1.0.21 | Maven Central `org.eclipse.tahu:tahu-core`, `tahu-edge`, `tahu-host` 1.0.21, SHA-256 of every jar in `adapters/tahu/dependencies.sha256` | independent, Java |
| `pysparkplug` | [pysparkplug](https://github.com/matteosox/pysparkplug) | 0.6.1 | PyPI, hashed in `adapters/pysparkplug/requirements.txt` | independent, Python |
| `sparkplugnet` | [SparkplugNet](https://github.com/SeppPenner/SparkplugNet) | 1.6.2 | NuGet `[1.6.2]`, content hashes in `adapters/sparkplugnet/adapter/packages.lock.json` | independent, C# |
| `srad` | [srad](https://github.com/dpazj/srad) | 0.7.0 | crates.io, checksums in `adapters/srad/Cargo.lock` | independent, Rust |
| `tahu-js` | [Eclipse Tahu sparkplug-client](https://github.com/eclipse-tahu/tahu/tree/master/javascript) | 3.2.4 | npm, integrity hashes in `adapters/tahu-js/package-lock.json` | independent, JavaScript |
| `sparkplughost` | [EvergenEnergy/sparkplughost](https://github.com/EvergenEnergy/sparkplughost) | v0.4.0 | Go module, checksum in `adapters/sparkplughost/go.sum`, vendored | independent, Go |

| Broker | Pinned | Image |
|--------|--------|-------|
| Eclipse Mosquitto | 2.1.4 | `eclipse-mosquitto:2.1.4-alpine`, by digest |
| HiveMQ Community Edition | 2026.6 | `hivemq/hivemq-ce:2026.6`, by digest |
| EMQX | 6.3.3 | `emqx/emqx:6.3.3`, by digest |
| NanoMQ | 0.25.7 | `emqx/nanomq:0.25.7`, by digest |

The base images are pinned by multi-arch index digest. Every pin is in
[versions.yaml](../versions.yaml), with the upstream commit of each version
(`revision`) and the lock file above (`lock`), and `scripts/check-versions.sh`
checks that it matches the Dockerfiles (also `own/*/Dockerfile`), the lock
files and the Makefile. `results.json` carries each `revision`.

The **Upstream** workflow (`.github/workflows/upstream.yml`, daily and on
demand) resolves the latest release of each adapter's library (Maven
Central, PyPI, NuGet, crates.io, npm, the Go module proxy) and of each
broker (Docker Hub). For each one newer than its pin it builds the adapter on
it, its lock file regenerated in a copy of the checkout, and runs the smoke
and cross-stack self-tests against the pinned other adapters; a newer broker
runs the cross-stack self-test of the pinned adapters. The known bugs of the
pinned version apply to the candidate, so it fails only on what is new and
reports a known bug that is gone as stale. A candidate is tested once per pin
and release. It also checks the digest of every base image, writes a
pin-vs-latest table to its job summary, keeps the issue "Upstream releases:
pins behind the latest" open while a pin is behind, and never changes a
pin. `make candidate-<name> CANDIDATE=<version or image>` runs the same
locally.

## Cross-stack matrix

`make interop-brokers` runs every host against every edge node (including
itself), on every fixture they share, on each broker. For each pairing it checks the
births, every update, the writes, rebirth on request and by call, device
death and birth, the host's `nodes` view, NDEATH on a clean stop, births
after a restart, the will after a crash and the primary host's STATE. A step
that needs a capability one side does not declare is skipped; a step that
fails because of a listed bug counts as a known bug.

| Host ↓ / Edge → | tahu | pysparkplug | sparkplugnet | srad | tahu-js |
|-----------------|:----:|:-----------:|:------------:|:----:|:-------:|
| **tahu** | pass | pass ² ³ | pass ⁷ | pass ⁷ | pass ⁶ |
| **pysparkplug** | pass ¹ | pass ² | pass ¹ | pass ¹ ³ | pass ¹ |
| **sparkplugnet** | pass | pass ² ⁴ ⁵ | pass | pass | pass ⁴ |
| **srad** | pass | pass ² ³ | pass | pass | pass ⁶ |
| **sparkplughost** | pass | pass ² | pass | pass | pass |

"pass" is no failure; the footnotes are the known bugs of the pairing. On
NanoMQ and HiveMQ CE, the pysparkplug, srad and sparkplughost hosts also
have the intermittent
[reordering](#messages-of-one-edge-node-arrive-out-of-order) finding.

¹ The pysparkplug host decodes [width-sized Int8 and Int16 only](#int8-and-int16-are-encoded-two-ways), a specification ambiguity (scalars).
² The pysparkplug edge [puts bdSeq + 1 in its NDEATH](#pysparkplug-ndeath-carries-the-next-bdseq).
³ [Metrics without a datatype](#metrics-without-a-datatype) in the commands of srad and Tahu and in srad's NDEATH, which pysparkplug cannot decode.
⁴ The SparkplugNet host [writes datatype 0 into its commands](#sparkplugnet-commands-carry-datatype-0), which the pysparkplug and tahu-js edges cannot decode.
⁵ The pysparkplug edge [sends names with aliases in data](#pysparkplug-data-carries-names-and-aliases), which the SparkplugNet host drops.
⁶ tahu-js [cannot decode commands without a datatype](#metrics-without-a-datatype) (from srad and Tahu).
⁷ The Tahu host [rejects a DBIRTH that reuses aliases](#tahu-host-rejects-a-dbirth-that-reuses-aliases).

Verified on 2026-11-29, with SparkplugNet 1.6.0 and HiveMQ CE 2026.5, by [CI run 46240816371](https://github.com/otfabric/sparkplugb-interop/actions/runs/46240816371),
commit 309b01d, on each broker (all three fixtures). Mosquitto is the same on
linux/amd64 and linux/arm64, the other brokers are on linux/amd64. The counts
are the last line of each job's log.

| Broker | Passed | Failed | Known bugs | Skipped (capability) |
|--------|-------:|-------:|-----------:|---------------------:|
| Mosquitto 2.1.4 | 805 | 0 | 141 | 125 |
| HiveMQ CE 2026.5 | 805 | 0 | 141 | 125 |
| EMQX 6.3.3 | 805 | 0 | 141 | 125 |
| NanoMQ 0.25.7 | 781 | 0 | 165 | 125 |

The difference between brokers is the intermittent findings, so a count moves
from run to run on HiveMQ CE and NanoMQ.


With the pins above, the four pairings of SparkplugNet 1.6.2 and srad pass on
2026-12-24 without a known bug, on Mosquitto and on HiveMQ CE 2026.6: 144
passed, 0 failed, 20 skipped on each. CI runs all pairings on every broker.

## Findings

Upstream reports and proposed fixes, per adapter: [SparkplugNet](../adapters/sparkplugnet/UPSTREAM.md), [Tahu](../adapters/tahu/UPSTREAM.md), [pysparkplug](../adapters/pysparkplug/UPSTREAM.md), [srad](../adapters/srad/UPSTREAM.md).

### Int8 and Int16 are encoded two ways

**Classification: specification ambiguity and interoperability
incompatibility, not a demonstrated violation of the specification.** No stack
below is non-compliant for the form it uses. The entries in
`tests/known-bugs.tsv` start with "Specification ambiguity:": they are known
differences between stacks, not bugs.

Specification ambiguity: negative Int8/Int16 encoding. Sparkplug B defines
Metric.int_value as protobuf uint32 but does not explicitly prescribe whether
negative Int8 and Int16 values must be sign-extended to 32 bits or represented
using their native bit width. Eclipse Tahu, SparkplugNet and srad (since 0.6.0)
use sign-extension, whereas pysparkplug uses width-sized representations. Both encodings
preserve the original two's-complement bit pattern, but implementations differ
in decoding behavior, resulting in interoperability failures. OT Fabric follows
the Eclipse Tahu convention when encoding and accepts both representations when
decoding.

Sign-extended, -8 is `0xFFFFFFF8`; width-sized, it is `0xF8` for an Int8 and
`0xFFF8` for an Int16. For a value that is not negative the two coincide. Tahu
sign-extension is the de facto reference: the Sparkplug TCK's encoder does the
same.

| Stack | Encodes | Decodes |
|-------|---------|---------|
| Eclipse Tahu 1.0.21 (Java) | sign-extended | both: truncates to the width |
| sparkplug-payload 1.0.3, in sparkplug-client (tahu-js) 3.2.4 | sign-extended | sign-extended only: a width-sized Int8 of -8 reads as 248 |
| SparkplugNet 1.6.2 | sign-extended | both (1.4.1 read sign-extended only and dropped the payload on a width-sized value) |
| pysparkplug 0.6.1 | width-sized | width-sized only: a sign-extended value raises `OverflowError` and the whole payload is dropped |
| srad 0.7.0 | sign-extended (0.5.0 and earlier: width-sized) | both: truncates to the width |
| sparkplughost v0.4.0 | not applicable | no decoding: it hands the host the protobuf metric |

The tahu-js and sparkplughost adapters report the low bits of the value
themselves, because a document must carry the type's value, so they read both
forms in the self-test; that is the adapter, not the library.

The scalars fixture has negative Int8 and Int16 values, down to the minimum of
each. The fixture says the value and each edge encodes it the way its stack
does, so every host meets both forms: from pysparkplug width-sized, from the
others sign-extended. The known differences reproduce only because
the forms differ, so a change in either stack shows as a stale entry.

Decoders that truncate also accept values that are neither form, such as `0x100`
for an Int8. No stack sends these, and a stricter decoder may reject them.

The ambiguity is worth raising with the Eclipse Sparkplug maintainers; nothing
has been filed from here.

### Int8 and Int16 inside DataSets, templates and properties

The `composite` fixture runs where the stacks have these values: Tahu, tahu-js
and SparkplugNet as edges, Tahu, SparkplugNet and sparkplughost as hosts.
pysparkplug has none of them. srad has templates and properties but no DataSet,
and its templates are generated from Rust types, so it does not declare the
fixture. Each of the three edges sign-extends in DataSet cells, template
parameters and members and properties, as it does in a metric.

`make int-vectors` publishes the payloads of `tests/int-vectors.tsv` to each
host as NBIRTHs: the boundary values of Int8 and Int16 in both forms, and values
of neither form. Each row is what the run gave:

| Host | Sign-extended | Width-sized | Neither form, such as `0x100` for an Int8 |
|------|---------------|-------------|--------------------------------------------|
| Tahu 1.0.21 | the value | the value | the low bits: 0 |
| SparkplugNet 1.6.2 | the value | the value | payload dropped |
| pysparkplug 0.6.1 | payload dropped | the value | payload dropped |
| srad 0.7.0 | the value | the value | the low bits: 0 |

Tahu and SparkplugNet behave the same in DataSet cells, template parameters and
members, and in properties. pysparkplug and srad get
metric vectors only. sparkplughost is left out of the table, because the values
are the adapter's reading.

sparkplug-payload 1.0.3, run directly on the same payloads, reads Int8 and Int16
from a metric, a property or a template member as a 32-bit integer: -8 from the
sign-extended form, 248 from the width-sized one, 256 from `0x100`. On any Int8
or Int16 DataSet cell or template parameter its decoder throws, because
`getDataSetValue` and `getTemplateParamValue` have no case for them. The adapter
has no host, so this is not in the matrix.

SparkplugNet 1.4.1 read a UInt32 metric, DataSet cell, property or parameter
from one field only; 1.5.0 reads `int_value` and `long_value`. Reported in
[SparkplugNet#129](https://github.com/SeppPenner/SparkplugNet/issues/129),
fixed by [#134](https://github.com/SeppPenner/SparkplugNet/pull/134).

### SparkplugNet host dropped properties

SparkplugNet 1.4.1 copied no `properties` in
`PayloadConverter.ConvertVersionBMetric`. Reported in
[SparkplugNet#127](https://github.com/SeppPenner/SparkplugNet/issues/127),
fixed by [#132](https://github.com/SeppPenner/SparkplugNet/pull/132) in 1.5.0.

### Tahu host leaves out a Template addressed by alias

A Template in a data message that has only an alias has no name, and Tahu 1.0.21
looks up the datatypes of its members under `/<member>`, which fails when they
carry none. Metrics of data messages should not carry a datatype, and the Tahu
edge omits them. The metric is left out of the decoded payload, with a warning.

Reported in [tahu#465](https://github.com/eclipse-tahu/tahu/issues/465), proposed fix [#466](https://github.com/eclipse-tahu/tahu/pull/466). It shows between real stacks too: a Tahu edge against a Tahu host on the `composite` fixture.

### SparkplugNet sent an empty template_ref

SparkplugNet 1.4.1 sent `template_ref` as the empty string on a definition,
which `[tck-id-payloads-template-definition-ref]` says omits it. Hosts in this
repository report an empty `version` or `templateRef` as absent, because Tahu's
decoder gives both as empty strings. Reported in
[SparkplugNet#128](https://github.com/SeppPenner/SparkplugNet/issues/128); 1.5.0
omits it.

### Tahu encodes UInt32 in long_value

The specification gives UInt32 the protobuf type `uint32`, that is
`int_value`. Eclipse Tahu 1.0.21 (`setLongValue`) and sparkplug-payload
(tahu-js) 3.2.4 write it to `long_value`; both read either field. srad 0.5.0
rejected the metric ("Value variant type was invalid"), 0.6.0 reads either
field; SparkplugNet 1.4.1 read `int_value` only and got 0, 1.5.0 reads both.
pysparkplug and sparkplughost read both, so every host of the matrix now does.

### Tahu host rejects a DBIRTH that reuses aliases

After a DDEATH, Tahu 1.0.21 keeps the aliases of the dead device. A DBIRTH
that announces the device again with the same aliases, as srad's does, is
rejected ("Not adding duplicated alias") and the host requests a rebirth.
Aliases are unique per edge node; a device that is born again may reuse its
own.

### Tahu publishes DDEATH before NDEATH

On a clean stop, Tahu's `EdgeClient.disconnect(true)` publishes a DDEATH for
every device before the NDEATH. Sparkplug allows it; the self-test expects
those DDEATHs.

### Metrics without a datatype

The specification requires the datatype in NBIRTH and DBIRTH and says it
SHOULD NOT be in NDATA, DDATA, NCMD and DCMD. srad 0.7.0 follows that,
also for the `bdSeq` metric of NDEATH and its will. Stacks that cannot decode
a metric without a datatype:

Tahu 1.0.21 sends its commands without datatypes too.

- pysparkplug 0.6.1, as an edge, fails on such an NCMD and disconnects; as a
  host, drops such an NDEATH, so the node stays online;
- tahu-js 3.2.4 decodes the value as `null` and applies no command;
- SparkplugNet up to 1.6.0, as a host, dropped such an NDEATH. Reported in
  [SparkplugNet#136](https://github.com/SeppPenner/SparkplugNet/issues/136),
  fixed by [#137](https://github.com/SeppPenner/SparkplugNet/pull/137) in 1.6.1.

### Commands carry no seq

`[tck-id-payloads-ncmd-seq]` and `[tck-id-payloads-dcmd-seq]`: NCMD and DCMD
MUST NOT include a sequence number. The SparkplugNet 1.4.1 application set
one, on which the pysparkplug 0.6.1 edge raises `TypeError`; 1.6.0 sets none.

### SparkplugNet commands carry datatype 0

The SparkplugNet 1.6.2 application writes `datatype` 0 (Unknown) into every
metric of NCMD and DCMD, and adds a `bdSeq` metric
(`AddSessionNumberToCommandMessages`, on by default). The pysparkplug 0.6.1
edge raises `NotImplementedError` on the datatype and disconnects; the tahu-js
3.2.4 edge decodes the value as `null` and applies no command, a rebirth
request included. Both are listed with
[metrics without a datatype](#metrics-without-a-datatype).

Its edge node adds the `bdSeq` metric to NDATA too, without a datatype, as
Sparkplug allows for a metric of the birth. A host that resolves the datatype
from its birth metrics needs to include the NBIRTH's `bdSeq` in them.

### pysparkplug data carries names and aliases

`[tck-id-payloads-alias-data-cmd-requirement]`: NDATA, DDATA, NCMD and DCMD of
an edge node that uses aliases carry the alias only. The pysparkplug 0.6.1 edge
sends the name and the alias. SparkplugNet 1.6.2, as a host, drops every such
metric ("has a name and an alias set"); the other hosts read the name. Tracked
upstream in [pysparkplug#23](https://github.com/matteosox/pysparkplug/issues/23).

### Metric timestamps

`[tck-id-payloads-metric-timestamp-in-...]`: every metric of NBIRTH, DBIRTH,
NDATA and DDATA MUST carry a timestamp. sparkplug-client (tahu-js) 3.2.4 adds
the `bdSeq` metric to NBIRTH without one; srad logs the payload as invalid
but keeps the birth.

### pysparkplug NDEATH carries the next bdSeq

pysparkplug 0.6.1 increments `bdSeq` right after publishing NBIRTH, so the
NDEATH of `EdgeNode.disconnect()` carries `bdSeq + 1`. Hosts that check that
the NDEATH matches the birth keep the node online.

### SparkplugNet host kept dead nodes online

SparkplugNet 1.4.1 updated its node and device states on NDEATH and DDEATH
through a LINQ iterator that was never enumerated, so dead nodes and devices
stayed online. Reported in
[SparkplugNet#126](https://github.com/SeppPenner/SparkplugNet/issues/126);
1.5.0 applies both and takes a node's devices offline with it. The host
resolves no aliases (`aliasResolution` false) and tracks no `seq` (`seqCheck`
false) in the adapter.

### SparkplugNet edge dropped device writes

SparkplugNet 1.4.1 filtered the metrics of a DCMD against the node's known
metrics instead of the device's, and resolved no aliases in commands. Reported
in [SparkplugNet#114](https://github.com/SeppPenner/SparkplugNet/issues/114);
fixed in 1.5.0. 1.6.0 resolves a command against the addressed node or device,
by name or by alias, and takes the datatype from the birth when the command has
none; it hands such a metric over by alias, without its name, and the adapter
looks the name up. The 1.6.0 edge also acts on `Node Control/Rebirth`
(`rebirthCommand`) with an NBIRTH that keeps the `bdSeq`. It does not declare
`primaryHost`: the adapter does not implement `--primary-host`, although the
library can wait for the host's STATE (`WaitForPrimaryHost`).

### SparkplugNet sends an empty password

SparkplugNet 1.4.1 defaults the user name and password to `""` and always
passes them to MQTTnet, which then sends a password flag without a user
name. MQTT 3.1.1 forbids that (MQTT-3.1.2-22) and NanoMQ refuses the
connection. The adapter sets both to `null`, so no credentials are sent.

### Messages of one edge node arrive out of order

MQTT orders messages per topic only. A Sparkplug edge node publishes on
several topics (NBIRTH, DBIRTH per device, NDATA, DDATA per device), and
`seq` is what orders them. NanoMQ 0.25.7 and HiveMQ CE 2026.6 deliver them,
in some runs, out of publishing order: a DBIRTH before its NBIRTH, a DDATA
before an earlier NDATA. The specification has the host wait a reorder
timeout for the missing message before it requests a rebirth. The
sparkplughost host resequences by `seq` once a node is born, but not across
its NBIRTH: it clears its buffer when the NBIRTH arrives, so a DBIRTH
delivered before it is lost. The adapter runs srad's host on `AppEventLoop`,
which hands messages over in arrival order (srad's `Resequencer` serves
`generic_app` only), and checks `seq` itself, so it requests a rebirth for a
message from a node it does not know yet. pysparkplug has no host application
of its own; the adapter's host applies messages in arrival order. Each takes the gap
for a lost message and requests a rebirth, or misreads data for which it has
no birth yet. Mosquitto and EMQX kept the order in every
run. The self-test compares messages as a set ordered by `seq`, and lists
the hosts' behaviour as an intermittent known bug on the two brokers.

### srad publishes NDEATH and its will on a clean stop

Since 0.6.0, srad's edge stops with `Client::disconnect_with_will`: it
publishes NDEATH and then closes the connection without an MQTT DISCONNECT,
so that the broker publishes the will too. That stands in for MQTT 5's
Disconnect with Will Message (reason code 0x04), which rumqttc cannot send.
A host gets two NDEATHs with the `bdSeq` of the birth; the second changes
nothing. The self-test accepts further NDEATHs after a clean stop when they
carry that `bdSeq`.

### NanoMQ published the will after an MQTT 5 DISCONNECT

srad's MQTT client (rumqttc) speaks MQTT 5 only. NanoMQ 0.25.7 publishes the
will of an MQTT 5 client after a DISCONNECT with reason code 0 (normal
disconnection), which MQTT 5 forbids, in some runs. With srad 0.5.0, which
disconnected normally on a clean stop, a late NDEATH with the `bdSeq` of the
previous session could take the restarted node offline. srad 0.6.0 and later
send no DISCONNECT on a clean stop, so the case no longer arises in the
matrix. HiveMQ CE, EMQX and Mosquitto publish no will after a normal
disconnect.

### Adapter limits

- The Tahu edge assigns its own aliases (from 0, `bdSeq` included), not the
  fixture's. The Tahu host requests a rebirth for a `seq` gap only after a
  5-second reorder timeout, as the specification describes, and reports only
  an NDEATH whose `bdSeq` matches the birth.
- tahu-js has no host: sparkplug-client is an edge node library. Its `bdSeq`
  is always 0.
- sparkplughost has no edge, and connects with its host ID as the MQTT client
  identifier, so `--client-id` must equal `--host-id`.
- srad's edge publishes its devices' births in an order it does not
  guarantee across a rebirth, which the contract allows. Since srad 0.6.0
  the edge answers a rebirth command itself and follows a primary host
  (`rebirthCommand`, the `rebirth` call and `primaryHost`).
- pysparkplug publishes data by name (`aliases` false).

## Platforms

| Platform | Status |
|----------|--------|
| linux/amd64 | Built and self-tested natively by CI and by the release workflow |
| linux/arm64 | Built and self-tested natively by CI and by the release workflow (arm64 runner); also locally |

The adapters have no architecture-specific code.
