# Issue fixes, 2026-11-29, round 4

This round targets 50 additional independently reviewed fixes after the 100 issue replies already delivered
Only entries with a verified comment in the delivery index count as delivered
Independent branches start at `6dcac2a08bef7ff03ff0c4e7876ff2b8117cf1b8`
The integration branch is [qq01-hub/magpie:fix/unanswered-issues-20261129-r4](https://github.com/qq01-hub/magpie/tree/fix/unanswered-issues-20261129-r4)
Issue state is checked at selection and immediately before replying, and each posted comment is read back

## Reviewed changes

| Issue | Behavior | Independent branch | Reviewed head |
| --- | --- | --- | --- |
| [#7850](https://github.com/yetone/magpie/issues/7850) | Keep official OpenAI image requests alive through route-specific HTTP/2 transport clones | [fix/r4-7850-openai-image-pings](https://github.com/qq01-hub/magpie/tree/fix/r4-7850-openai-image-pings) | `8c98da10ada6a653d1a4da3ec0d3c45f0998cca0` |
| [#8115](https://github.com/yetone/magpie/issues/8115) | Let long model-test errors receive wheel and pointer input over an open editor | [fix/r4-8115-model-error-scroll](https://github.com/qq01-hub/magpie/tree/fix/r4-8115-model-error-scroll) | `a1c2912ad86a68bc10161ee0cb2bb82227376323` |
| [#7937](https://github.com/yetone/magpie/issues/7937) | Restore the original agy-cli search history when Codex returns a pending tool result | [fix/r4-7937-agy-search-history](https://github.com/qq01-hub/magpie/tree/fix/r4-7937-agy-search-history) | `b007327219980c5b766d55c8adba52c2e27b7c2c` |
| [#6822](https://github.com/yetone/magpie/issues/6822) | Keep domains and versions intact in skill-router summaries | [fix/r4-6822-router-sentence-boundaries](https://github.com/qq01-hub/magpie/tree/fix/r4-6822-router-sentence-boundaries) | `5b6b7b078b94330c1a5e0be2022bf6ef1b73d483` |
| [#8121](https://github.com/yetone/magpie/issues/8121) | Wrap provider preference words and checkbox text within the editor | [fix/r4-8121-provider-editor-overflow](https://github.com/qq01-hub/magpie/tree/fix/r4-8121-provider-editor-overflow) | `f9571f58f81ea9acbd47fd231610549722b72711` |
| [#8122](https://github.com/yetone/magpie/issues/8122) | Preserve direct project assignments across plugin replacement using stable member identities | [fix/r4-8122-project-plugin-skills](https://github.com/qq01-hub/magpie/tree/fix/r4-8122-project-plugin-skills) | `3605dad411eb5a80ecca67e11aa4d4b3ff40fc62` |
| [#7293](https://github.com/yetone/magpie/issues/7293) | Preserve IdeaLab Gemini schemas and tool signatures through cleanup and mixed histories | [fix/r4-7293-idealab-gemini-tools](https://github.com/qq01-hub/magpie/tree/fix/r4-7293-idealab-gemini-tools) | `63f488b28419dc1ec3bb1a853eeb20493e673e64` |
| [#5375](https://github.com/yetone/magpie/issues/5375) | Advertise permitted V1 subagent models in Codex Code Mode and Responses Lite | [fix/r4-5375-codex-code-mode-catalog](https://github.com/qq01-hub/magpie/tree/fix/r4-5375-codex-code-mode-catalog) | `54137753c58c3544828efe90a2f03c715a9172b4` |
| [#6069](https://github.com/yetone/magpie/issues/6069) | Retry inclusive output-token minimum errors at the stated minimum | [fix/r4-6069-inclusive-token-floor](https://github.com/qq01-hub/magpie/tree/fix/r4-6069-inclusive-token-floor) | `55c349337a5a8a7a4c74c658c2173acf78983745` |
| [#5302](https://github.com/yetone/magpie/issues/5302) | Exclude recognized third-party hook-only configurations from agent detection | [fix/r4-5302-integration-only-detection](https://github.com/qq01-hub/magpie/tree/fix/r4-5302-integration-only-detection) | `26f62097dcc5180eb3d3810c23c34ce2a5b7a411` |

### #7850

Ported qqqqqcy's original `8ef258576f2fc937197ce18b2a88b26be8a387e7` with its authorship, then checked the policy boundaries independently
Only drawing requests to the official OpenAI image generation/edit endpoints use the 25-second repeat interval; route-specific transport clones retain it
The old behavior produced only one ping in the local HTTP/2 fixture, while the fixed connection keeps sending pings
The independent review passed 8 top-level tests, 17 tests and subtests, with no failures or skips (`r4-7850-main-review.jsonl`)
It covers edits, host case, explicit ports, lookalike hosts, ordinary requests, existing draw deadlines, idle connection cleanup and GOAWAY reconnection; the worker's selected race and Windows/Linux vet checks also passed
No live image generation or real proxy route check was run

### #8115

The modal made the status message's entire footer inert, so a visible long error could not receive the wheel or pointer
The footer and status now remain active while its other controls stay inert, and closing restores the page
The independent integrated run passed 18 browser cases with no failures or skips (`8115-main-review.log`): five languages in Chromium/WebKit, modal closing and hover behavior
Checks scroll to the final line of the reported 429 message, ensure the editor underneath stays still, and verify the other footer controls and closing behavior; the script-size budget also passed without an increase
Adjacent Cancel/Close failures are tracked by existing #7808 and reproduced on the unchanged base; they are not included in the passing 18-case count
The hover fixture's initial rAF wait was also reproduced on the base and made deterministic with an explicit outside pointer and 50ms polling, retaining the existing timeouts
Native WebView2 was not tested

### #7937

Ported WillSuo's `ece558366e460242f6fd2764fc192e69455c5918` with its authorship, then added independent caller-path and scope tests
Responses-to-Anthropic requests for agy-cli with a stable session can restore a saved parallel search batch through opaque references, including when the client omits sources
The bounded encrypted cache separates caller, session, subagent, provider, account and model
The original reference encoder failed the new test, and removing the save hook, translation restore hook or account scope each produced a separate behavioral failure
The independent review passed 8 top-level tests, 27 tests and subtests, with no failures or skips (`r4-7937-main-review.jsonl`)
Its loopback SearXNG searches must both arrive before completing, then the real searchRounds/Responses whole-or-SSE/translate path rebuilds the same upstream prefix, including preceding text, original tool IDs, arguments and results
Other checks cover tampered, partial, reordered, corrupt and expired records, the 1 MiB per-round, 2048-record and 16 MiB total limits; 13 selected tests also passed race checking and Windows/Linux package vet
No live agy-cli, ACP peer, Bun host or vendor validation was run

### #6822

The first-sentence summary now treats ASCII `. ! ?` as sentence endings only before Unicode whitespace or the end of text, preserving domain names, versions, decimals and file extensions
Chinese stops, semicolons, newlines and the existing character budget retain their behavior
The reporter's `usemagpie.ai` fixture failed before the change both in the summary and in the generated SKILL.md, including a repeated Sync
The independent review passed 5 top-level tests, 18 tests and subtests, with no failures or skips (`r4-6822-main-review.jsonl`), covering 13 punctuation cases, real temporary-home file projection and the existing length/whole-name/Unicode budget guards
The same selected tests passed race checking, and Windows/Linux library package vet passed
The reporter's fixture and diagnosis are credited with a Co-authored-by trailer
No live agent or Linux runtime check was run

### #8121

Provider preference names can wrap a word wider than their column, and the advanced editor's single-line field-label rule no longer applies to checkbox text
With both CSS changes removed, the final regression fails for characters outside the name column and for a 25px horizontal wheel movement (372px client width, 397px scroll width)
The independent integrated run passed 10 German browser cases in Chromium/WebKit at 420/1100px and narrow web layout, with no failures or skips (`8121-main-review.log`)
The worker also completed 20 default-font adjacent cases covering provider layout and checkbox save requests
An earlier 42-case five-language matrix was interrupted after 28 completed passing cases when the worker channel ended; the remaining 14 passed in a separate finished run, with all 42 distinct case names recorded in `8121-matrix-receipt.json`
That split record is not presented as a clean, single full-matrix run
The tests use the product's existing Verdana font preference and Linux platform class in Windows headless browsers to reproduce the width constraint; native Linux and WebView2 were not tested
Existing #8104 still covers the separate date-control overlap, also visible in the reviewed screenshot, and is not claimed fixed here

### #8122

Same-name plugin imports and updates preserve direct project skill/MCP assignments, their agent filters and skill-group memberships only for the same successfully reinstalled members
Skill identities use the normalized plugin-relative source directory and declared name, while MCP identities use the declared server name; saved installed names remain reserved during replacement
Review exposed and reproduced five additional failure modes: a new member inheriting a deleted alias, a new member taking a survivor's alias, a second update confusing the aliases, deletion of the first of two same-name skills, and ambiguous legacy migration after a member was removed
Each produced a behavioral failure before its correction
The worker's final 13 selected tests passed, and the final 9 replacement tests passed race checking; Windows/Linux library vet also passed
The independent review passed 9 top-level tests, 11 tests and subtests in two finished runs (`r4-8122-main-review.jsonl`, `r4-8122-main-legacy-review.jsonl`), including actual projected files and subsequent synchronization
An unreadable previous manifest stops replacement before writes, and legacy duplicates with incomplete ownership do not inherit assignments
Legacy records without identity metadata are migrated from the old manifest and owned members once; arbitrary manual identity swaps that the old data cannot distinguish have no external provenance to recover
Only temporary local plugin/project fixtures were used, without executing their MCP commands or real agents

### #7293

Ported zhangxy-zju's `aa1a27a4280f26965d58a24caf65dcada68aeb7f` with its authorship, keeping nullable unions and direct thoughtSignature compatibility scoped to the configured IdeaLab Gemini Chat endpoint
Review then repaired direct-signature transfer when dropping a nameless call, preserved signatures already on the surviving call, and checked every carried signature field so mixed fields cannot hide a known foreign signature or erase an own signature
The original four test groups failed on the base; the new cleanup and mixed-signature regressions also failed on the author's patch, including failures observed in the actual outbound HTTP body
The independent final review passed 17 top-level tests, 87 tests and subtests, with no failures or skips (`r4-7293-main-review.jsonl`); the same 17-test selection passed race checking and Windows/Linux gateway vet
Coverage includes Chat/Responses/Anthropic clients, whole/SSE replies, lookalike hosts, other models, schema unions, signed tool round trips, nameless call/result pairing and mixed-provider fields
No real IdeaLab service or installed client was exercised, and the author's live-service observations are not represented as this run's validation

### #5375

Adapted Atmospenguin's `3494bf79e45edb91d0bdba30fed600e8447fc3d9`, preserving its author and the current base's additional_tools/developer-model-catalog support
V1 Code Mode's custom exec tool now exposes the permitted subagent catalog alongside ALL_TOOLS, deduplicated and capped at 200 IDs
The fixed-model precedence notice, V2 boundary and key-specific model allowance remain in effect
New helper and real Handler-to-recorded-Responses-upstream tests failed with the original production code; both normal tools and Lite additional_tools then passed without exposing models outside the calling gateway key's allowance
The independent review passed 9 top-level tests, 48 tests and subtests, with no failures or skips (`r4-5375-main-review.jsonl`); the same selected set passed race checking and Windows/Linux gateway vet
Tests also cover idempotence, unchanged client-owned instructions/history, namespaced and searched tools, and existing catalog paths
No real Codex UI or vendor service was run

### #6069

The existing token-floor parser recognizes `greater than or equal to N` as an inclusive minimum, retaining strict-greater-than behavior, the existing limit and the one-retry policy
The reporter's exact error fails with the old parser, including actual Handler-to-Responses-upstream requests from Responses, Chat and Messages clients
The corrected fixture answers each request's actual stream mode; an earlier malformed-success-fixture 502 was corrected before repeating final red/green checks and is not counted as a product regression
The independent review passed 5 top-level tests, 8 tests and subtests, with no failures or skips (`r4-6069-main-review.jsonl`); the same selected tests passed race checking and Windows/Linux gateway vet
Checks assert requests of 1 then exactly 16 tokens, leave a user value of 32 untouched, stop after one retry on persistent rejection, and cover field spelling, case, strict/inclusive limits, 1024/1025 and invalid fields
The reporter's literal fixture is credited; no real Claude Desktop or relay service was used

### #5302

Recognized Orca/CodeIsland Kimi hooks and the reported disabled Ping Island OpenClaw entry no longer establish installation by themselves, through either the config-file gate or its directory fallback
The recognizer is restricted to those agents' own paths and complete known command/config shapes; independent executables, application evidence and other files still detect the agent
User settings, extra hooks, unknown keys/events, malformed files and unrecognized wrappers remain conservative evidence
The old production code failed all four reported fixtures at the actual Detected/file/directory gates; an additional unknown-event test also failed before narrowing the recognizer
The independent review passed 10 top-level tests, 56 tests and subtests, with no failures or skips (`r4-5302-main-review.jsonl`), including cache invalidation after file changes
The worker's same selected tests passed race checking, and Windows/Linux agent vet passed
The report-time Orca and CodeIsland installer formats were inspected, and Drswith's reproduction is credited
Tests use temporary homes and fake executable presence only; POSIX hook commands are literal inputs, not executed shell commands, and no macOS client or real integration was run

## Completed batch checks

### Batch 1: #7850, #8115, #7937, #6822, #8121

Tested production head: `04f3f22c6bdd4d886a1fe6e91ad7d5e010087253`
The following documentation commit changes no production or test code

- Selected integrated Go regressions: 22 top-level tests, 63 tests and subtests, 0 failed and 0 skipped across gateway, netproxy, library and gui (`r4-batch1-final-regressions.jsonl`)
- Integrated browser reviews: 18 status/error cases for #8115 and 10 provider-layout cases for #8121, each finished with no failures or skips
- #8121 default-font neighbor checks: 20 cases passed, including checkbox save requests and provider preference layouts
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch1-windows-vet.log`, `r4-batch1-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch1-linux-vet.log`, `r4-batch1-linux-build.log`)
- Changed Go files: gofmt -l printed nothing; the complete base-to-head diff passed git diff --check
- The UI detector reported 14 existing patterns in app.css/app.js, all outside the changed lines; it is not a clean-detector claim or a reason to alter unrelated design

No full test suite was run in this round, and the existing #7808 and #8104 browser failures remain explicitly outside these selected passing checks

### Batch 2: #8122, #7293, #5375, #6069, #5302

Tested production head: `b19296431fcdee6014b7a29ce361c9c6c41c16c6`
The following documentation commit changes no production or test code

- Selected integrated Go regressions: 51 top-level tests, 211 tests and subtests, 0 failed and 0 skipped across library, gateway, agent and gui (`r4-batch2-final-regressions.jsonl`)
- The library replacement cases include the separately reviewed legacy partial-duplicate regression; the GUI selection includes the unchanged core script budget
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch2-windows-vet.log`, `r4-batch2-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch2-linux-vet.log`, `r4-batch2-linux-build.log`)
- Changed Go files: gofmt -l printed nothing; base-to-head and working diff checks passed
- This batch changes no GUI assets and reuses the completed first-batch browser validation

No full repository suite or real vendor/client run was performed
The separately investigated #7667 update-window change is not in this batch: two adjacent WebKit initial-visibility checks failed before a successful rerun, and their cause is still being investigated

## Environment and limits

Windows 11 amd64, Go 1.26.8, with the Go SDK, build cache, module cache and temporary directories on D:
Tests use temporary homes, local fixtures, fake executables or loopback servers
Only exact reviewed test selections run, avoiding tests that launch real desktop applications, installers or services
Each batch records its actual red/green tests, relevant boundary and race checks, builds and unverified behavior
No full repository suite or real vendor/client coverage is implied by a passing selected regression run
Linux vet/build checks are cross-platform compilation checks, not Linux runtime tests
