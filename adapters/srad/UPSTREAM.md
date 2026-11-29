# srad upstream reports

| Finding | Issue | Proposed fix | Fixed in |
|---|---|---|---|
| Width-sized Int8 and Int16 do not decode on some hosts, for information | [#46](https://github.com/dpazj/srad/issues/46) | none, waits for [sparkplug#453](https://github.com/eclipse-sparkplug/sparkplug/issues/453) | 0.6.0 ([#47](https://github.com/dpazj/srad/pull/47): sign-extends when encoding, reads both forms) |
