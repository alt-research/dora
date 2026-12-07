# ETH2030 explorer visual acceptance

The explorer follows the current [ETH2030 website](https://eth2030.com/) design,
checked against its actual page and current `site/src/app/globals.css` source.

| Role | Dark | Light |
| --- | --- | --- |
| Background | `#090813` | `#FCFBFE` |
| Panel | `#14131F` | `#F3F1F8` |
| Primary text | `#F7F7FA` | `#15131F` |
| Accent | `#C598FF` | `#7A46D8` |
| Positive state | `#99CEB2` | `#1D7A52` |

Global rules now cover navigation, search, typography, surfaces, controls,
semantic badges, tables, tabs and proof evidence. The PQC overview uses actual
service readiness/process counters and actual retained signature activity.
Custom configured names and logos are retained. No chain state, schema, proof
logic, profile rules, expected roots or independently pinned clients change.

Theme choices retain the existing local-storage key, follow both system
palettes in auto mode, tolerate denied storage, and restore keyboard focus to
the interactive selector. Seven shipped-script regressions exercise these paths. The 16 combinations
of foreground/muted/dim/accent text on both principal surfaces and palettes
have a minimum contrast of 5.07:1.
Homepage first paint uses the configured epoch length; the regression covers
8, 32 and 64 slots rather than forcing a 32-slot display.

## Real browser coverage

A separate preview used a copy of a previously verified closed explorer backup,
read-only EL/CL endpoints and the existing server-side readiness GET. No signer
material or fresh proof/signature jobs were created.

- Desktop 1440px: homepage, PQC, slot evidence, slot, transaction and validator.
- Mobile 390px: all six routes have document width 390px without page overflow;
  wide evidence tables retain their horizontal table scrolling.
- Light, dark and system preference; menu open/close; search for 363 resolves the
  actual slot; theme selection returns focus to the interactive control.
- Service states and canonical/orphan/proof/download distinctions stay visible.

![Dark PQC overview](pqc-dark-final.png)
![Dark network overview](home-dark-final.png)
![Light PQC overview](pqc-light-final.png)
![Mobile light overview](pqc-mobile-light-final.png)

## Source and verification

Runtime implementation: `edc7826ccdb5868baee910639e27f4723bae2206`.
Both client submodule pins remain identical to merged `eth2030/694f7adf`.

Local uncached normal and race suites, affected rendering race tests, `go vet`,
CI-version staticcheck and unchanged API-doc generation pass. Run the added
behavior regression using `node --test tools/theme_behavior.test.cjs`.
The production Docker build uses real `npm ci`/webpack assets and bounded native
Go compilation (`GOMAXPROCS=2 GOMEMLIMIT=768MiB`).

## Retained-network production acceptance

Native ARM64 image: `sha256:5fbd38ef40183962c922018b92314b90fe8e989a909a0287d2713bfe1118e122`.
The screenshots above are from the deployed production image at port 49080.

| Public checks after deployment | Independent network 49080 | Retained network 50080 |
| --- | ---: | ---: |
| Canonical aggregate blocks | 57 | 67 |
| Canonical inline blocks | 2 | 0 |
| Accessible frozen-workload transaction pages | 144 | 144 |
| Aggregate proof bytes | 8,934,464 | 10,408,360 |
| EL peers checked | 3 | 3 |
| Losing payloads retained separately | 10 | 0 |

Both unchanged read-only audits reconstruct the original 25-field private
headers, transaction MPT roots, frozen transaction IDs, claims and exact public
wire/proof downloads. This is public evidence consistency verification against
the accepted EL campaign, not a new native signature-verifier execution.
No new signatures, leaves, proof jobs, genesis or expected roots are produced.

Only Dora is stopped/recreated on each network. Complete closed SQLite/Pebble
backups have identical SHA-256 inventories and pass SQLite integrity checks:
107 files/577,086,271 bytes on the independent network and
385 files/3,004,868,870 bytes on the retained network. All 10/9 other services retain
the same container IDs and start times. The retained network keeps both an old `explorer.sqlite` (137 distinct
transactions) and the configured active `explorer-v2.sqlite` (144). The earlier
claim of seven active relational omissions measured the unused file and is
withdrawn. Both files remain backed up unchanged; see the
[full data audit correction](../../reviews/pq8288-devnet-data-audit/active-database-correction.json).

- [Deployment summaries](deployment-receipts.json)
- [Independent public evidence](public-audit-independent.json)
- [Retained public evidence](public-audit-retained.json)
- [Palette contrast calculations](palette-contrast.json)

Run the unchanged audit for either deployment using its three retained RPCs:

```sh
/path/to/qualified-venv/bin/python tools/pqc_display_audit.py \
  --dora http://127.0.0.1:49080 \
  --rpc http://127.0.0.1:49001 --rpc http://127.0.0.1:49011 --rpc http://127.0.0.1:49021 \
  --campaign /path/to/existing-campaign --el-source /path/to/eth2030 \
  --output /tmp/explorer-public-audit.json
```

The bounded build/deploy window has35 successful live health samples with no
failed or execution-unverified node sample; both networks advance and retain a
common finalized root in the final sample. [Health summary](build-deploy-health.json).
