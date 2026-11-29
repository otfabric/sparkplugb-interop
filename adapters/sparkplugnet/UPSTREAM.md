# SparkplugNet upstream reports

What we reported to [SparkplugNet](https://github.com/SeppPenner/SparkplugNet), found by this adapter against version 1.4.1. SparkplugNet 1.5.0 fixed all six; the pin is 1.6.0. Findings are in [docs/COMPATIBILITY.md](../../docs/COMPATIBILITY.md). When a fix is released, update the pin in `versions.yaml` and drop the matching lines of `tests/known-bugs.tsv`.

| Finding | Issue | Proposed fix | Fixed in |
|---|---|---|---|
| Int8 and Int16 in the width-sized form drop the payload | [#125](https://github.com/SeppPenner/SparkplugNet/issues/125) | none, waits for [sparkplug#453](https://github.com/eclipse-sparkplug/sparkplug/issues/453) | 1.5.0 ([18b336c](https://github.com/SeppPenner/SparkplugNet/commit/18b336c90d270d1a977a267731f818bb5a5ecc18)) |
| Dead nodes and devices stay online | [#126](https://github.com/SeppPenner/SparkplugNet/issues/126) | [#130](https://github.com/SeppPenner/SparkplugNet/pull/130) | 1.5.0 |
| Device writes are dropped | [#114](https://github.com/SeppPenner/SparkplugNet/issues/114), [our comment](https://github.com/SeppPenner/SparkplugNet/issues/114#issuecomment-6563350863) | [#131](https://github.com/SeppPenner/SparkplugNet/pull/131) | 1.5.0 |
| Metric properties are dropped on decode | [#127](https://github.com/SeppPenner/SparkplugNet/issues/127) | [#132](https://github.com/SeppPenner/SparkplugNet/pull/132) | 1.5.0 (#132 merged) |
| Empty `template_ref` on a definition | [#128](https://github.com/SeppPenner/SparkplugNet/issues/128) | [#133](https://github.com/SeppPenner/SparkplugNet/pull/133) | 1.5.0 |
| UInt32 reads as 0 from the other protobuf field | [#129](https://github.com/SeppPenner/SparkplugNet/issues/129) | [#134](https://github.com/SeppPenner/SparkplugNet/pull/134) | 1.5.0 (#134 merged) |

Not reported: a metric without a datatype throws (1.4.1, still in 1.6.0), and `seq` in commands (1.4.1; 1.6.0 sets none). Found on 1.6.0, not reported: commands carry datatype 0 and a `bdSeq` metric ([COMPATIBILITY](../../docs/COMPATIBILITY.md#sparkplugnet-commands-carry-datatype-0)).
