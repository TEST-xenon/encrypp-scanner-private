# Benchmarks and results

Private, never exported. Three dated reports in one place; the newest numbers are in `brain.md`. Gate scripts and the baseline are in `_workspace/refactor`.

```mermaid
flowchart LR
  C[Code change] --> G[Go gate: format, vet, tests, both builds]
  G --> B[bench.py run on labelled corpus, 35 real repos, 4 products]
  B --> D{Output equals baseline?}
  D -- yes --> OK[No change in findings]
  D -- no --> R[bench.py diff: lost or worse findings]
```

## Results (2026-12-10)
Measured on the current source, on one Windows 11 machine.

### In short

- Of the 20 problems found on real code, 18 are fixed. Hand-written detection is
  built but untested on its own. The release checks have not been run.
- `go vet`, `go test` (both builds), and the knowledge check pass.
- On the labelled test set the tool finds 162 of 178 uses, with 28 false alarms.
- **A clean report does not mean a project has no weak cryptography.**

### The 20 problems

| # | Problem | State |
|---|---|---|
| 1 | Indirect values not followed | fixed for variables, fields and parameters; limited across files |
| 2 | Misuse not checked | fixed, with gaps (see below) |
| 3 | Hand-written encryption not detected | detector built; no tests or schema docs of its own |
| 4–12 | Missing names and rules, values lost, scripts and config lists not read | fixed |
| 13–16 | Noise and wrong fields | fixed |
| 17 | Only a NIST policy | added `bsi`, `eu`, `uk`. No CNSA 2.0: the NSA documents refused download |
| 18 | Unconfirmed facts | entities 32 → 10; about 510 binding sources still marked `verify` |
| 19 | A rule for a .NET method that does not exist | removed (costs one corpus match) |
| 20 | Release and safety checks never run | **not done** |

### Labelled test set

208 cases in 12 directories (`..\test_repos`). Strict scoring: the finding must be
on the labelled line.

| | Before stage 15 | Now |
|---|---|---|
| Found | 155 | 162 of 178 |
| Missed | 23 | 16 |
| False alarms | 31 | 28 |
| Precision / recall | | 0.853 / 0.910 |
| F1 | 0.852 | 0.880 |

None of the 29 "should not be reported" cases got a finding.

| Language | Found | False alarms | Missed |
|---|---|---|---|
| c | 14 | 1 | 2 |
| config | 12 | 20 | 4 |
| cpp | 7 | 0 | 0 |
| csharp | 12 | 1 | 4 |
| go | 18 | 1 | 0 |
| java | 18 | 1 | 0 |
| javascript | 15 | 3 | 1 |
| manifests | 15 | 0 | 0 |
| pem | 7 | 0 | 0 |
| python | 28 | 0 | 1 |
| rust | 10 | 0 | 3 |
| typescript | 6 | 1 | 1 |

Most false alarms are in config files, largely because every entry of a cipher
list is reported and the labels name only some.

### OWASP Benchmark 1.2 (Java)

| Category | Found | False alarms |
|---|---|---|
| Weak cipher | 130 of 130 | 0 |
| Weak random | 218 of 218 | 0 |
| Weak hash | 89 of 129 | 0 |

The other 40 weak hashes are reported as `ambiguous`: a properties file and the
code's default disagree.

### CryptoAPI-Bench (Java, harder shapes)

| Category | Found |
|---|---|
| Broken cipher | 25 of 30 |
| Broken hash | 20 of 24 |
| ECB mode | 4 of 6 |
| Weak public-key size | 2 of 5 |
| Plain HTTP | 6 of 6 |
| Weak random | 1 of 1 |
| Certificate check disabled | 3 of 3 |
| Hostname check disabled | 1 of 1 |
| Hard-coded PBE password | 5 of 8 |
| Hard-coded key store password | 4 of 7 |
| Static IV | 4 of 8 |
| Static salt | 3 of 7 |
| Low PBE iteration count | 3 of 7 |
| Hard-coded key | 2 of 8 |
| Predictable seed | 3 of 13 |
| Raw socket without hostname check | 0 of 1 |

The broken cipher, broken hash and ECB rows also show many "false alarms" (10 of
13 correct cases). Those cases write a weak algorithm and then replace it on a
branch. The weak call is in the code, so it is reported.

### 28 public projects

- No crashes. The slowest project took about 15 seconds.
- 103 of 162 algorithms in the family tests appeared at least once. Some were not
  in these projects at all, so this is not a detection rate.
- Hybrid post-quantum key exchange: 0 of 9 seen.

### Hand-written cryptography

- All 4 labelled cases are found.
- 98 findings in 8 of the 28 projects (OpenSSH, libsodium, Crypto++, Go's
  x/crypto and CIRCL, PyCryptodome, crypto-js, forge).
- False-alarm check: in the Go and Python standard libraries, outside Go's crypto
  packages, there is one hit and it is a real ChaCha.

Found: AES, DES, Blowfish, SM4, MD2, MD5, SHA-1, SHA-2, SHA-3, SM3, ChaCha,
Salsa20, RC4, HMAC, ML-KEM, ML-DSA, repeating-key XOR, ECB built in a loop.

Missed: invented ciphers, RSA and elliptic-curve arithmetic, Poly1305 and several
less common algorithms, code that computes its tables while running (crypto-js
AES and MD5), disguised code.

### How far to trust these numbers

The labelled set and CryptoAPI-Bench were read while fixing their failures, so
both overstate how well the tool does on new code. The fingerprints for
hand-written code were adjusted after looking at the public projects. There is no
held-out benchmark.

### Not done

- Tests and fuzzing for the hand-written detector; its data file is not in
  `docs/KNOWLEDGE_SCHEMA.md`.
- `go test -race`, `govulncheck`, a lint of `ci.yml`, `goreleaser check`. CI has
  never run.
- Before a release (maintainer only): choose the repository, create the data
  signing keys, set the data and feedback URLs, deploy the feedback worker, fill
  in the contact details in `PRIVACY.md`, check the product name.

### Engine restructure (branch `refactor/engine`, 2026-12-15)

The scanner was restructured without changing what it reports. On the frozen
benchmark (labelled corpus, audited repository, about 36 real repositories and
the four large products) every output file is byte-identical to the run before
the restructure: corpus strict TP 161, FP 29, FN 17 (precision 0.847, recall
0.904, F1 0.875), audited repository 547 of 648 lines. Nothing improved and
nothing got worse. Go tests pass in both builds. Hard-coded language branches
fell from 229 to 51, crypto names in code from 138 to 90, magic limits from 97
to 29; the full table is in `D:\Encryp\Encryp\_workspace\refactor\metrics.md`. Not run: `-race`,
CI, Linux and macOS. Not started: the detection improvements (Swift and Dart
bindings, Scala and Groovy syntax, cross-file helper calls for C#, PHP, Ruby and
Rust, the C++ digit separator `1'000`).

### Reproduce

```
go test ./... -count=1
go run . scan ..\test_repos --format json --rel-to ..\test_repos --output findings.json
go run . score --truth ..\test_repos --findings findings.json
bash tools/fetch_real_repos.sh      # latest commits; ..\real_repos\fetched.tsv has the measured ones
go build -o inv.exe .
python -I tools/real_repo_report.py inv.exe ..\real_repos report
```


## Restructure benchmark (2026-12-15)
Run on branch `refactor/engine`, 2026-12-15, tagged build (`-tags gotreesitter_no_copyleft`), strict mode.
Source of every number: `D:\Encryp\Encryp\_workspace\refactor\runs\FINAL` (final run) and `D:\Encryp\Encryp\_workspace\refactor\baseline\out-tagged` (frozen baseline).

### 1. Result in one table

| Check | Result |
|---|---|
| Output files compared with the baseline | 43 |
| Files byte-identical to the baseline | **43 of 43** |
| Findings lost or worse (`bench.py diff`) | **0** |
| Go gate (format, vet, all tests, both builds, knowledge check) | **pass** |

The restructure changed no output. Nothing improved and nothing got worse.

### 2. What was scanned

| Target | Count | How it is judged |
|---|---:|---|
| Labelled corpus (`test_repos`, scanned once from its root) | 1 corpus, 208 labelled cases, 12 languages | scored against the answer key |
| Audited repository (`REPO`) | 1 | scored line by line against a frozen 648-line inventory |
| Real open-source repositories | 35 | output must match the baseline exactly (no answer key) |
| Large products (keycloak, mattermost, sentry, vault) | 4 | output must match the baseline exactly (no answer key) |
| **Scan targets in total** | **41** | |

The 43 compared files are the 36 per-repository outputs (35 real repositories and the audited repository), the 4 product outputs, and the 3 corpus and audit outputs.

### 3. Labelled corpus (strict)

| Metric | Value |
|---|---:|
| Labelled cases | 208 |
| Cases with a vulnerability or use to find (TP + FN) | 178 |
| Safe cases (true negatives) | 29 |
| Cases where the right answer is "unknown" | 1 |
| True positives (TP) | 161 |
| False positives (FP) | 29 |
| False negatives (FN) | 17 |
| **Precision** | **0.847** |
| **Recall** | **0.904** |
| **F1** | **0.875** |
| Macro precision / recall / F1 (mean over 12 languages) | 0.896 / 0.903 / 0.893 |
| Lenient mode: TP / FP / FN | 162 / 28 / 16 |
| Lenient mode: precision / recall / F1 | 0.853 / 0.910 / 0.880 |
| Safe cases that got a finding | 0 of 29 |
| Answerable cases with a resolved answer | 164 of 178 (92.1%) |
| Recall on the resolved ones | 98.2% |
| Cases that should be "unknown", correctly left unknown | 1 of 1 |

#### 3.1 By language

| Language | TP | FP | FN | Precision | Recall | F1 |
|---|---:|---:|---:|---:|---:|---:|
| c | 14 | 1 | 2 | 0.933 | 0.875 | 0.903 |
| config | 11 | 20 | 5 | 0.355 | 0.688 | 0.468 |
| cpp | 7 | 0 | 0 | 1.000 | 1.000 | 1.000 |
| csharp | 12 | 1 | 4 | 0.923 | 0.750 | 0.828 |
| go | 18 | 1 | 0 | 0.947 | 1.000 | 0.973 |
| java | 18 | 2 | 0 | 0.900 | 1.000 | 0.947 |
| javascript | 15 | 3 | 1 | 0.833 | 0.938 | 0.882 |
| manifests | 15 | 0 | 0 | 1.000 | 1.000 | 1.000 |
| pem | 7 | 0 | 0 | 1.000 | 1.000 | 1.000 |
| python | 28 | 0 | 1 | 1.000 | 0.966 | 0.982 |
| rust | 10 | 0 | 3 | 1.000 | 0.769 | 0.870 |
| typescript | 6 | 1 | 1 | 0.857 | 0.857 | 0.857 |
| **Total** | **161** | **29** | **17** | **0.847** | **0.904** | **0.875** |

#### 3.2 Accuracy of the fields of the 161 true positives

| Field | Correct | Total | Accuracy |
|---|---:|---:|---:|
| evidence level | 161 | 161 | 100.0% |
| hash | 13 | 13 | 100.0% |
| key bits | 24 | 24 | 100.0% |
| mode | 22 | 22 | 100.0% |
| curve | 4 | 4 | 100.0% |
| primitive | 146 | 161 | 90.7% |
| context | 145 | 161 | 90.1% |
| padding | 8 | 9 | 88.9% |
| flags | 76 | 161 | 47.2% |

### 4. Audited repository (`REPO`, 648 lines in the frozen inventory)

| Category | Found | Total | Share |
|---|---:|---:|---:|
| Hashing and KDF | 48 | 48 | 100.0% |
| Randomness | 298 | 303 | 98.3% |
| Signatures, tokens and checks | 29 | 36 | 80.6% |
| TLS, SSH and transport | 154 | 180 | 85.6% |
| Symmetric encryption | 16 | 24 | 66.7% |
| MLS operations | 2 | 25 | 8.0% |
| Dependency leads | 0 | 32 | 0.0% |
| **All** | **547** | **648** | **84.4%** |

Extra lines reported outside the inventory: 0.

### 5. Public benchmarks (inside the real-repository run)

#### 5.1 OWASP Benchmark 1.2, crypto categories

| Category | TP | FN | FP | TN | Found | False alarms |
|---|---:|---:|---:|---:|---:|---:|
| crypto | 130 | 0 | 0 | 116 | 100% | 0% |
| hash | 89 | 40 | 0 | 107 | 69% | 0% |
| weakrand | 218 | 0 | 0 | 275 | 100% | 0% |
| **All** | **437** | **40** | **0** | **498** | **91.6%** | **0%** |

All 40 missed hash cases are reported as ambiguous, not silently dropped.

#### 5.2 CryptoAPI-Bench (171 labelled cases, 1 not on disk)

| Category | TP | FN | FP | TN | Found |
|---|---:|---:|---:|---:|---:|
| brokencrypto | 25 | 5 | 5 | 1 | 83% |
| brokenhash | 20 | 4 | 4 | 1 | 83% |
| dummycertvalidation | 3 | 0 | 0 | 0 | 100% |
| dummyhostnameverifier | 1 | 0 | 0 | 1 | 100% |
| ecbcrypto | 4 | 2 | 1 | 1 | 67% |
| http | 0 | 6 | 0 | 2 | 0% |
| impropersslsocketfactory | 0 | 1 | 0 | 0 | 0% |
| insecureasymmetriccrypto | 2 | 3 | 0 | 1 | 40% |
| pbeiteration | 4 | 3 | 0 | 2 | 57% |
| predictablecryptographickey | 2 | 6 | 0 | 2 | 25% |
| predictablekeystorepassword | 4 | 3 | 0 | 3 | 57% |
| predictablepbepassword | 5 | 3 | 0 | 3 | 62% |
| predictableseeds | 3 | 10 | 0 | 3 | 23% |
| staticinitializationvector | 4 | 4 | 0 | 2 | 50% |
| staticsalts | 3 | 4 | 0 | 2 | 43% |
| untrustedprng | 1 | 0 | 0 | 1 | 100% |
| **All (170 on disk)** | **81** | **54** | **10** | **25** | **60.0%** |

### 6. Algorithm families seen across the real repositories

| Family | Seen | Of | Not seen |
|---|---:|---:|---|
| 01 block ciphers | 9 | 10 | Camellia |
| 02 stream ciphers | 2 | 3 | XOR-cipher |
| 03 modes | 4 | 6 | CFB, OFB |
| 04 AEAD | 7 | 8 | Ascon-AEAD128 |
| 05 hashes | 23 | 27 | Ascon-Hash256, BLAKE3, Keccak-256, Streebog |
| 06 MACs | 7 | 13 | GMAC, HMAC-SHA-224, HMAC-SHA-512/256, HMAC-SHA3-256, KMAC128, KMAC256 |
| 07 KDFs | 16 | 16 | none |
| 08 random generators | 9 | 15 | CTR_DRBG, DRBG, Dual_EC_DRBG, HMAC_DRBG, Hash_DRBG, SmallRng |
| 09 public key | 5 | 5 | none |
| 10 signatures | 7 | 8 | JWS-none |
| 11 key exchange | 4 | 12 | DH-group1, DH-group14, RSA-key-transport, ffdhe2048 to ffdhe8192 |
| 12 post-quantum KEM | 3 | 9 | Classic-McEliece, FrodoKEM, HQC, Kyber, SIKE, sntrup761 |
| 13 post-quantum signatures | 9 | 21 | FN-DSA, LMS, Rainbow, SLH-DSA variants, SPHINCS+ |
| 14 hybrid | 0 | 9 | all nine |
| **All** | **105** | **162** | |

"Not seen" means no scanned repository contained it, not that the scanner would miss it.

### 7. Output volume and run time

| Target | Findings | Files covered | Scan time (s) |
|---|---:|---:|---:|
| 36 repository scans (35 real plus `REPO`) | 11,610 | n/a | 0.4 to 61.9 each |
| keycloak | 936 | 13,745 | 633 |
| mattermost | 216 | 16,585 | 678 |
| sentry | 2,947 | 24,043 | 786 |
| vault | 1,119 | 9,670 | 251 |

Product times are for four scans running in parallel on one machine, so they are indicative only.

### 8. Engine restructure metrics (before to after)

| Metric | Before | After |
|---|---:|---:|
| Language-name branches outside the `lang` table | 229 | 51 |
| Crypto names written in code | 138 | 90 |
| Magic numeric limits | 97 | 29 |
| Functions over 100 lines | 29 | 26 |
| Longest function (`scan.Run` before, `Lex` after) | 433 lines | 212 lines |
| Readers importing `walk` | 9 | 0 |
| Concrete readers imported by `scan` | 19 | 0 |
| Copies of the import-name rule | 3 | 1 |
| Copies of `EnvMatch` | 2 | 1 |
| Cycle workaround (adapter copy) | 1 | 0 |

Of the 51 remaining language branches, 19 are the reader table in `readers/registry` and 18 are in `knowledge/bindings.go`. The remaining crypto names are mostly shell-reader program names and format identifiers kept on purpose.

### 9. What this report does not show

- The labelled corpus and CryptoAPI-Bench were read while fixing their failures, so both overstate performance on new code. There is no held-out benchmark.
- The 35 real repositories and 4 products have no answer key. For them the only check is that output equals the baseline.
- Not run: `go test -race`, CI, Linux, macOS.
- No detection improvement was made in this work, so the 17 misses and 29 false positives are unchanged. Config files cause 20 of the 29 false positives.


## Held-out products
### Release gate

The 80% goal is **unmet**. The four products have been pinned and scanned read-only, but their selected files have not had two independent operation-labeling passes. The existing fixture score was visible during development and is not evidence of performance on these products.

Release requires useful-operation precision and recall of at least 80% in the pooled labeled sample, at least 70% on each measure for each product, and at least 80% agreement on three severity bands. Full-inventory recall, triage accuracy, quantum-algorithm accuracy and file-coverage gaps are reported separately. A scan is never called complete when the report has unresolved algorithms or file gaps.

### Pinned products and diagnostic scans

Repositories and scan artifacts live in `D:\Encryp\Encryp\_workspace\holdout-products`, outside the scanner project. The repositories were checked out to these commits and were not built, imported or executed. The scans below used the updated readers before the later `js-sha256` and `uuid` v4 bindings; they are coverage diagnostics, not final scored results. The selection manifests remain unlabeled and record the current knowledge lock SHA-256 `84e72b5d68cc13bf2e12a948e77df2af7da596dc8a3d66bf909f16a8b25c0b2a` before labeling.

| Product | Commit | Review | Background | Leads | Coverage gaps | Unsupported or unclassified | Files seen | Unknown findings |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| Vault (Go) | `1dbd3f21bceca24be1b451bdc071e2d8711686a3` | 335 | 546 | 162 | 3,901 | 3,849 | 9,670 | 3 |
| Keycloak (Java) | `07fdad35f7ec0fbed18a3cb73401f38695de20f5` | 210 | 512 | 303 | 2,272 | 1,493 | 13,745 | 254 |
| Mattermost (Go/TypeScript) | `f804a8c60eb2582c5ac846088a91de9e00b23f50` | 36 | 161 | 27 | 6,924 | 2,289 | 16,585 | 1 |
| Sentry (Python/TypeScript) | `8d24a66271b61be2cdf0868fcad911ed32aa4786` | 113 | 2,798 | 8 | 2,689 | 2,306 | 24,043 | 45 |

Counts are distinct files for coverage and emitted records for findings and leads. They do not measure correctness. Coverage gaps include binary, oversized, unsupported and unclassified files; the unsupported column counts `no-reader` and `unclassified` only. Product scan JSON contains `coverage_gaps` and one `coverage_files` record per seen file.

The final stripped Windows CLI is 21,209,600 bytes. Keycloak and Mattermost scans were observed near 1.4 GB working memory before the wrapper-summary retention optimization; its memory impact has not been independently benchmarked. Large-repository memory use remains a release concern for a lightweight CLI.

### Audited development repository

A read-only rescan of the earlier audited repository using `--no-suppress --as-of 2026-12-12` is saved as `D:\Encryp\Encryp\_workspace\scan-post-final.json`. Against the audit's verified lower-bound inventory of 614 distinct operation/control `file:line` anchors, the scanner now anchors 359 (58.5%), up from 296 (48.2%). The 63 recovered anchors are three hashes and 60 random-number/UUID uses, mostly incidental Background inventory. The prior Unix-socket HTTP false alarm at `backend/open_webui/utils/machines/managed.py:236` is absent, and six dependency declarations are leads rather than operation findings. This comparison does not validate algorithm details, severity or held-out useful precision and recall. The final report has 4,836 visible file-coverage gaps, including partially parsed Svelte, Vue and HTML files.

The same rescan resolves `hmac.new(..., hashlib.sha256)` at `backend/open_webui/utils/auth.py:64` as HMAC with a SHA-256 digest, correcting one algorithm-detail error from the audit.

### Sampling and labeling protocol

`tools/heldout_select.py` selects 35 source and 15 configuration candidates by a fixed crypto/authentication/transport vocabulary in tracked **path names**, then 25 files from the remaining tracked files using seed `20261211`. It records the product commit and SHA-256 of the scanner knowledge lock before labeling. The four selection manifests currently say `unlabeled` and each has 50 candidates plus 25 random files. If fewer than 30 useful operations are found in a product, increase `--extra-blocks` by one and label the next fixed block of 25 ranked candidate files; the original random sample stays fixed. File selection does not read scanner findings.

Each reviewer labels every crypto-related operation and every scanner finding in the selected files independently, including benign uses, operation kind, resolution status, algorithm sets, unresolved algorithms, triage and severity. Adjudicate every disagreement. `tools/heldout_freeze.py` requires the two passes and adjudicated anchors to agree on coverage and writes a canonical JSONL file plus a digest in the selection manifest. The independent-review requirement is procedural; the tool cannot establish that reviewers did not consult one another. Freeze labels **before** the final whole-repository scan and do not tune rules to those labels. After a failed gate, use a fresh untouched holdout for later claims.

`tools/heldout_score.py` accepts one `--product SELECTION LABELS SCAN` triple per product. It rejects unfrozen labels, a changed label digest, labels outside the sample and samples with fewer than 30 useful operations. It groups findings by `file:line`, demands an exact set of known and allowed algorithms for a true positive, and reports useful precision/recall, per-product results, triage accuracy, three-band severity agreement, quantum-algorithm accuracy, full-inventory recall and coverage gaps. When one operation has several findings, its status is `unknown` if any part is unknown, otherwise `ambiguous` if any part is ambiguous. `allowed_algorithms` are possibilities, not a selected runtime algorithm. An unknown algorithm is an empty known-algorithm set with a reason in the finding. The score describes only the selected files, even though scans run on whole repositories.

### Current limitations

The present scanner follows simple wrapper parameters through at most eight call hops, but cannot resolve every wrapper, TLS client call, protocol negotiation or random-value destination. It does not model all version-dependent library defaults or every receiver type. The type inference added for Python constructor assignments is local and conservative; conflicting assignments produce an unknown result. Unsupported files remain visible gaps. No product precision, recall or severity agreement percentage is claimed until independent labels are frozen and scored.

### Verification status

`go test ./...`, `python tools/test_heldout_score.py` and `go run . knowledge check` passed. All four pinned checkouts remained clean after the read-only scans. The product reports and selection manifests are retained outside the scanner project; the original `report.json` was not overwritten. The release gate remains **unmet** because the two independent labeling passes and frozen adjudicated labels are still outstanding.

## Engine handoff check, 2026-12-29

The labelled corpus has 178 answerable positive cases. A `mentioned` finding counts as a true positive when it matches a labelled case; the default row also has many extra mentions, which count as false positives when unmatched. The before rows are the handoff's recorded pre-builder baseline; the after rows were rescored on this tree with the `gotreesitter_no_copyleft` build and unchanged labels.

| Scan | Before TP / FP / FN | After TP / FP / FN | After precision / recall |
|---|---:|---:|---:|
| `--mentions=false` | 163 / 29 / 15 | 164 / 28 / 14 | 0.854 / 0.921 |
| Default | 170 / 92 / 8 | 171 / 90 / 7 | 0.655 / 0.961 |

The manifest subset remains 15 of 15. The audited repository reached 560 of 648 anchors in the full benchmark run, above the plan's 547 floor. The four product scans are coverage diagnostics only: Keycloak 285 Review / 7,988 Background / 2,340 leads / 1,811 coverage gaps; Mattermost 47 / 927 / 100 / 2,350; Sentry 205 / 4,553 / 97 / 2,367; Vault 415 / 9,105 / 685 / 4,181. These counts do not measure correctness or satisfy the held-out release gate.

The pre-builder tree was reconstructed from the saved patch and confirmed at 163 / 29 / 15 in strict `--mentions=false` mode. Full tagged benchmark outputs are in `_workspace/refactor/runs/CODEX-base-rebuilt` and `CODEX-2026-12-29`; the latter predates the final inert namespace entries, which only affect leads. The benchmark diff reports 195 lost or changed finding identities, principally the intended OpenSSH key-type correction, C# property outcomes, and explicit Go token-family references. The audited repository is 560 / 648 in both runs. The diff is a review list, not an accuracy score.

Clean scan time used tagged binaries, one scanner process at a time, alternating baseline and current three times per product with `--offline --workers 2` and no Docker workload. Vault medians were 38.497 s and 37.114 s (current 3.59% faster); Mattermost medians were 103.681 s and 99.036 s (current 4.48% faster). Raw times are in `_workspace/research/scan-time-2026-12-29/times.json`. The first baseline run of each product was slower from cold cache and was retained in the median.

The opt-in `--library-calls` survey over 39 real repositories produced 620 generic findings, including 179 in production files. A saved random sample of 150 includes algorithm selectors and registry calls that do not perform the named operation; several applications also exceed the plan's 5% Review-growth limit. The rule remains off by default. The sample and per-repository counts are in `_workspace/research/libcalls-2026-12-29/`. These repositories were present during development, so they are only a weak unseen-code check.
