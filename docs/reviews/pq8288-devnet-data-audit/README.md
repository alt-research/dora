# Private PQC/8288 explorer audit evidence

Read [REPORT.zh-CN.md](REPORT.zh-CN.md) first. It distinguishes the authorized
private genesis profile, native block aggregation, remaining node integration,
public EIP differences and the host-capacity incident. It is not a declaration
that complete EIP-8288 mempool recursion has been implemented.

Evidence is intentionally scoped by phase:

- `surfaces-*-baseline.json`: initial523-request observations.
- `surfaces-*-fixed.json`: d4ee2302 HTTP/data fixes before the export/cache follow-up.
- `surfaces-*-67b34414.json`: next image, including the startup VRF-cache failure.
- `cross-page-startup-cache-failure.json`: preserved failed comparison; do not relabel it as a pass.
- `surfaces-*-final.json`, `cross-page-*-final.json`: final public observations; the report identifies the exact runtime image.
- `public-*.json`: independent header/trie/wire/claim/download checks; these explicitly do not claim native cryptographic re-verification.
- `native-*.json`: genuine pinned SDK positive and negative cryptographic checks.
- `all-retained-payload-availability.json`: full pagination inventory, including15 beacon-orphan payloads outside the PQC overview.
- `private-execution-exports-final.json`: all151 private header/body/wire/withdrawal exports and288 canonical receipt comparisons; the optional log timestamp extension is scoped separately.
- `private-download-matrix-before.json`, `private-download-matrix-final.json`: preserved six failing downloads and final22/22 acceptance.
- `retained-runtime-provenance.json`: actual older retained EL/CL, distinct from the primary network and newer native audit SDK.
- `native-volume-canary.json`: isolated identical-image/database storage diagnosis, not a production migration.
- `header-cache-final.json`: complete signature download and warm-cache parity.
- `live-health-*.json`: direct EL and CL progression acceptance; older CL-only build samples have a narrower scope.
- `disk-*`, `retained-el-reopen.json`, `verified-el-resumes.json`: preserved failure, cold snapshots, original-database recovery and per-role resume records.
- `active-database-correction.json`: the retained network actually runs explorer-v2.sqlite with144 transactions; the earlier137 count belongs to an unused legacy file.
- `hosted-code-ci.json`: successful code CI on its exact recorded commit. Final branch and PR checks remain separate GitHub gates.

Driver `.txt` files and public witnesses contain no signing keys or service
credentials. Native drivers only verify; they do not submit transactions or
issue new EL proof jobs. Online VC/CL consensus activity is a separate process.
Raw HTTP bodies and detailed local build logs are retained outside git; checked-in
receipts include response/log hashes and qualified summaries. Complete cold
backups stay in private campaign directories.

`files.sha256.json` binds every evidence file in this directory except itself.
Preserve earlier observations and add a scoped correction rather than silently
rewriting a failed or mis-scoped receipt.
