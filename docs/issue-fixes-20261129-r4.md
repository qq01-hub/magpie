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
| [#6132](https://github.com/yetone/magpie/issues/6132) | Recognize NIM unsupported parameter lists without dropping accepted reasoning fields | [fix/r4-6132-nim-unsupported-parameters](https://github.com/qq01-hub/magpie/tree/fix/r4-6132-nim-unsupported-parameters) | `ed605ff2cc0d91ace7b210677c6e92620e8f0565` |
| [#8112](https://github.com/yetone/magpie/issues/8112) | Apply the actual routed key's rate in request details, consistently with the ledger and CSV | [fix/r4-8112-request-key-cost](https://github.com/qq01-hub/magpie/tree/fix/r4-8112-request-key-cost) | `c0287ed0e40d37ebc553ede8c31e3d4555a74fb2` |
| [#6833](https://github.com/yetone/magpie/issues/6833) | Treat quoted onboarding text as history once the resumed input prompt is drawn | [fix/r4-6833-quoted-ready-history](https://github.com/qq01-hub/magpie/tree/fix/r4-6833-quoted-ready-history) | `4a868f5fa47cc80c3d9a1e71a01ac2de717ea020` |
| [#8110](https://github.com/yetone/magpie/issues/8110) | Save a summary model's known context window while preserving explicit settings | [fix/r4-8110-summary-context-window](https://github.com/qq01-hub/magpie/tree/fix/r4-8110-summary-context-window) | `1549153ba3e2ac2055cad92eb292a07246786cb3` |
| [#7425](https://github.com/yetone/magpie/issues/7425) | Keep Codex Session routing and saved rule decisions scoped to the native thread | [fix/r4-7425-codex-thread-affinity](https://github.com/qq01-hub/magpie/tree/fix/r4-7425-codex-thread-affinity) | `ef38b9b1b06e330c79948fafcffb66350718d390` |
| [#7667](https://github.com/yetone/magpie/issues/7667) | Share clicked update and download progress between the panel and full window | [fix/r4-7667-update-window-state](https://github.com/qq01-hub/magpie/tree/fix/r4-7667-update-window-state) | `d5da833cb0fcc42bc8eb27d7faacd20ac3fead0f` |
| [#6943](https://github.com/yetone/magpie/issues/6943) | Keep keyed OMP providers on explicit API-key authentication | [fix/r4-6943-omp-key-auth](https://github.com/qq01-hub/magpie/tree/fix/r4-6943-omp-key-auth) | `e0002543d9845367480579505cd7674c1ed45625` |
| [#8118](https://github.com/yetone/magpie/issues/8118) | Include GMI Cloud in the site import builders and landing preview | [fix/r4-8118-gmi-import](https://github.com/qq01-hub/magpie/tree/fix/r4-8118-gmi-import) | `51f59b87c8b4cdbfdc662e01c28ee62bb237df3c` |
| [#6737](https://github.com/yetone/magpie/issues/6737) | Lowercase generated skill aliases while preserving source names and collision handling | [fix/r4-6737-lowercase-skill-alias](https://github.com/qq01-hub/magpie/tree/fix/r4-6737-lowercase-skill-alias) | `47881fc579007468bfd882aea622c3779d79c87d` |
| [#7571](https://github.com/yetone/magpie/issues/7571) | Read plan-specific catalogs without losing fallback models, prices or user choices | [fix/r4-7571-plan-catalog-regions](https://github.com/qq01-hub/magpie/tree/fix/r4-7571-plan-catalog-regions) | `dad5694013f894d3808027a82ed40d68a3894daa` |
| [#7570](https://github.com/yetone/magpie/issues/7570) | Keep provider panels clear of Advanced during opening and resizing | [fix/r4-7570-provider-panel-advanced](https://github.com/qq01-hub/magpie/tree/fix/r4-7570-provider-panel-advanced) | `5890cff119e50729d2e1f4ce3ec4566329efbd96` |
| [#7040](https://github.com/yetone/magpie/issues/7040) | Bound generated Claude compaction settings to its accepted positive range | [fix/r4-7040-small-claude-window](https://github.com/qq01-hub/magpie/tree/fix/r4-7040-small-claude-window) | `21a34d369b680499a6e95f06a2fd592ffa72a765` |
| [#6595](https://github.com/yetone/magpie/issues/6595) | Preserve Messages stop reasons and sequences through buffered plugin replies | [fix/r4-6595-buffered-stop-sequence](https://github.com/qq01-hub/magpie/tree/fix/r4-6595-buffered-stop-sequence) | `e132862c3385806012156abbcd2641f7ba16b9e8` |
| [#7137](https://github.com/yetone/magpie/issues/7137) | Route WSL agents through their distro-local skills and Linux paths | [fix/r4-7137-wsl-skill-router](https://github.com/qq01-hub/magpie/tree/fix/r4-7137-wsl-skill-router) | `0b0eacd0458e982e36c6a1d06132cf50764a8a56` |
| [#5144](https://github.com/yetone/magpie/issues/5144) | Match Codex credit-priority switches to the existing compact reset controls | [fix/r4-5144-codex-switch-sizes](https://github.com/qq01-hub/magpie/tree/fix/r4-5144-codex-switch-sizes) | `750f97ba9666d04da3c6a7a99d5fdfb2c0d2923f` |
| [#6105](https://github.com/yetone/magpie/issues/6105) | Refresh managed catalogs in secondary local Codex homes | [fix/r4-6105-secondary-codex-catalogs](https://github.com/qq01-hub/magpie/tree/fix/r4-6105-secondary-codex-catalogs) | `1cf9352d932a10b22d532a326451c5b3e5eef95a` |
| [#4211](https://github.com/yetone/magpie/issues/4211) | Pass allowed provider reply headers through image and video routes | [fix/r4-4211-media-reply-headers](https://github.com/qq01-hub/magpie/tree/fix/r4-4211-media-reply-headers) | `2c2ffe4ae991df51932d1a93eae4d000454f6302` |
| [#7164](https://github.com/yetone/magpie/issues/7164) | Omit Pi cache-warming metadata on stateful agy-cli routes | [fix/r4-7164-pi-stateful-prompt-cache](https://github.com/qq01-hub/magpie/tree/fix/r4-7164-pi-stateful-prompt-cache) | `f1315716f38d2291d8da92b054e545643ed26b9b` |
| [#7104](https://github.com/yetone/magpie/issues/7104) | Advertise legacy Fast on Codex entries that offer priority | [fix/r4-7104-codex-group-fast-tier](https://github.com/qq01-hub/magpie/tree/fix/r4-7104-codex-group-fast-tier) | `4fc1fc251f332116109bd309e8c5b58f03b16ca3` |
| [#5512](https://github.com/yetone/magpie/issues/5512) | Keep skill status tags readable with measured virtual-list heights | [fix/r4-5512-library-row-tags](https://github.com/qq01-hub/magpie/tree/fix/r4-5512-library-row-tags) | `64c7714a2caa8e9a9aa8250ef113abc4bd7c488e` |
| [#5736](https://github.com/yetone/magpie/issues/5736) | End eligible small relayed probes with native length terminals | [fix/r4-5736-relayed-probe-cap-end](https://github.com/qq01-hub/magpie/tree/fix/r4-5736-relayed-probe-cap-end) | `7a16f7b7de8c49eda5b45145e6e37e580cf86d7c` |
| [#4045](https://github.com/yetone/magpie/issues/4045) | Explain unavailable masking Original and comparison views | [fix/r4-4045-mask-unavailable-reason](https://github.com/qq01-hub/magpie/tree/fix/r4-4045-mask-unavailable-reason) | `626e40fe2c0cdf77062e9d88302e204b6028148f` |
| [#4774](https://github.com/yetone/magpie/issues/4774) | Keep Command Code usage-value credits out of a key's dollar balance | [fix/r4-4774-commandcode-balance-units](https://github.com/qq01-hub/magpie/tree/fix/r4-4774-commandcode-balance-units) | `95d403512ff933c79ca4e73a9f013b1b141d916c` |
| [#4789](https://github.com/yetone/magpie/issues/4789) | Explain setup-token reuse separately from renewable Claude sign-ins | [fix/r4-4789-claude-import-token-warning](https://github.com/qq01-hub/magpie/tree/fix/r4-4789-claude-import-token-warning) | `4466ba4dc8a3cf3f86826a665d3f6582c73b7c73` |
| [#6739](https://github.com/yetone/magpie/issues/6739) | Keep the scrolled mirror settings row steady when editing | [fix/r4-6739-mirror-scroll-anchor](https://github.com/qq01-hub/magpie/tree/fix/r4-6739-mirror-scroll-anchor) | `e9df5dc06e9efd5ee4b407da6f46300818c00d31` |
| [#5172](https://github.com/yetone/magpie/issues/5172) | Explain dsh root lookup and prevent unreachable project additions | [fix/r4-5172-dsh-project-root](https://github.com/qq01-hub/magpie/tree/fix/r4-5172-dsh-project-root) | `0844870ac13ecf0da5e6809dfc45023d890edd00` |
| [#6970](https://github.com/yetone/magpie/issues/6970) | Keep manual nonchat models on their own APIs, including aliases | [fix/r4-6970-nonchat-model-listing](https://github.com/qq01-hub/magpie/tree/fix/r4-6970-nonchat-model-listing) | `995112cdc531f91d12e46d4cb2c601b81cb6f5e9` |
| [#4484](https://github.com/yetone/magpie/issues/4484) | Keep the last provider row clickable through the sticky footer | [fix/r4-4484-provider-footer-click](https://github.com/qq01-hub/magpie/tree/fix/r4-4484-provider-footer-click) | `508412e47e01394a7df291d6b6e49d176b49f3e2` |
| [#4591](https://github.com/yetone/magpie/issues/4591) | Price native session token shares with their recorded provider | [fix/r4-4591-session-provider-prices](https://github.com/qq01-hub/magpie/tree/fix/r4-4591-session-provider-prices) | `008f3493f545192def43432b7967ea00d64ddf88` |
| [#6750](https://github.com/yetone/magpie/issues/6750) | Explicitly adopt rewritten shared skills from their lock with ownership checks | [fix/r4-6750-explicit-lock-origin](https://github.com/qq01-hub/magpie/tree/fix/r4-6750-explicit-lock-origin) | `ebe9c791b8415f1d3cccde0c26ba2113b686b261` |
| [#5764](https://github.com/yetone/magpie/issues/5764) | Localize streamed loop errors without confusing vendor quota failures | [fix/r4-5764-reply-loop-language](https://github.com/qq01-hub/magpie/tree/fix/r4-5764-reply-loop-language) | `e758d28d4f86dab535277185890c1b67b32130f7` |
| [#5352](https://github.com/yetone/magpie/issues/5352) | Offer available media models in handmade groups without changing literal ids | [fix/r4-5352-media-group-model-picker](https://github.com/qq01-hub/magpie/tree/fix/r4-5352-media-group-model-picker) | `485c3b7d2a021838a6ab8af831829a3497fe9eab` |
| [#5206](https://github.com/yetone/magpie/issues/5206) | Prefer the selected GitHub release or tag date with bounded fallback queries | [fix/r4-5206-github-release-date](https://github.com/qq01-hub/magpie/tree/fix/r4-5206-github-release-date) | `0d0386d6cff290d6d172f9f29cc92d853860745f` |
| [#4187](https://github.com/yetone/magpie/issues/4187) | Disclose a page plugin's hooks and local service alongside its API reads | [fix/r4-4187-page-plugin-disclosure](https://github.com/qq01-hub/magpie/tree/fix/r4-4187-page-plugin-disclosure) | `eb23022686941b341c2ee4763ae75486cb321a76` |
| [#4311](https://github.com/yetone/magpie/issues/4311) | Retry a held stream's off-effort refusal without learning account or unrelated errors | [fix/r4-4311-stream-effort-refusal](https://github.com/qq01-hub/magpie/tree/fix/r4-4311-stream-effort-refusal) | `b904e87569d62fd294da375197675d38a30221ff` |
| [#3536](https://github.com/yetone/magpie/issues/3536) | Write independent MCP startup timeouts for supported agents while preserving user values | [fix/r4-3536-mcp-startup-timeouts](https://github.com/qq01-hub/magpie/tree/fix/r4-3536-mcp-startup-timeouts) | `f47c88859db7d6cff535a9e3870224e0f4c1ed23` |
| [#4634](https://github.com/yetone/magpie/issues/4634) | Keep disappeared configured agent homes from being recreated by direct writers | [fix/r4-4634-agent-folder-gone](https://github.com/qq01-hub/magpie/tree/fix/r4-4634-agent-folder-gone) | `007475b8cb2b6a051684443ec2817505cae2e9c1` |
| [#6640](https://github.com/yetone/magpie/issues/6640) | Preserve the last upgrade's notes range after restart without repeating the popup | [fix/r4-6640-persist-notes-range](https://github.com/qq01-hub/magpie/tree/fix/r4-6640-persist-notes-range) | `e0490148e23492da65c40fee4c141f4f7c4e3fab` |
| [#6982](https://github.com/yetone/magpie/issues/6982) | Name the provider beside routing keys in request details without duplicating headings | [fix/r4-6982-route-provider-labels](https://github.com/qq01-hub/magpie/tree/fix/r4-6982-route-provider-labels) | `b7ffd1e5a405e6fc7d4f556132cb436e005ccc37` |
| [#6540](https://github.com/yetone/magpie/issues/6540) | Keep opaque Gemini thought signatures readable by strict bytes clients and restore their original value | [fix/r4-6540-gemini-signature-bytes](https://github.com/qq01-hub/magpie/tree/fix/r4-6540-gemini-signature-bytes) | `3a0d7e0372b03dcb3f1aff9e4e0cbecf404468d6` |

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

### #6132

The optional-field refusal reader recognizes NVIDIA NIM's explicit `Unsupported parameter(s)` list and uses the existing learned retry path
It drops only the named root fields, preserving the caller's accepted reasoning_effort, native thinking and metadata, with learning scoped to the provider
The original literal and actual Handler requests failed before the fix; a second behavioral red exposed bare nested paths and array indices being mistaken for root fields, then the complete field boundary was corrected
The independent review passed 8 top-level tests, 215 tests and subtests, with no failures or skips (`r4-6132-main-review.jsonl`), covering high/max, whole/SSE replies, subsequent requests, nested locations, value errors and proxy error wrappers
The same selected set passed race checking, and Windows/Linux gateway vet passed
The reporter's error is credited; all HTTP calls use in-memory transports, without real NIM or Codex validation

### #8112

Compact routing usage now retains the actual provider key ID using the full ledger's existing JSON field, and PricingRecord passes it to the same price calculation as CSV
All six routeUsage production callers, advisor rows and deferred usage carry their actual key identity; native unmanaged Codex requests explicitly have none
Using the report's 582 uncached input, 2542 output and 53760 cache-read tokens, the real local gateway/ledger/CSV path priced two keys at 0.0070312 and 0.04794 while the old route API returned 0.03196 for both
That mismatch and the advisor identity loss were reproduced before the fix
The initial fixture mistakenly used explicit model-price overrides, which intentionally ignore key multipliers; it was corrected to a fixed local catalog before the valid red/green run and is not counted as a product failure
The independent review passed 9 top-level tests, 13 tests and subtests, with no failures or skips (`r4-8112-main-review.jsonl`), including the GUI route API after changing the selected key, compressed history, legacy JSON, embeddings/rerank and decision failover
The same set passed race checking, and Windows/Linux gateway/gui vet passed
Old compact history without a key ID retains provider pricing rather than inventing an identity; older full ledger history that already carries the ID remains readable
No GUI asset changes or new browser matrix were needed, and no real provider or client was used

### #6833

Adapted coder-tq's `ed9513e91b425334e8f33a5c70d61cee49eabb8f` with its authorship, keeping the current base's optionDialog, headingDialog and endSettle behavior
The base had already repaired part of the trust-question case, but quoted sign-in text still made an already drawn prompt fail initialization; the author's saved screen and pure in-memory tests reproduce that remaining failure
The ready loop now recognizes the prompt before handling quoted onboarding text, while still waiting for the MCP tool list
The independent review passed 7 top-level tests, 31 tests and subtests across two finished runs (`r4-6833-main-review.jsonl`, `r4-6833-main-current-trust-review.jsonl`), with no failures or skips
The added review boundary feeds the existing real 2.1.329 ANSI trust screen through ready and verifies it remains unanswered, with no synthetic keypress
The author's adapted six-test selection passed race checking five times, and the final seven-test selection passed race checking; Windows/Linux claudetui vet passed
No real Claude process, authentication, installer or terminal subprocess was started, and Linux/macOS runtimes were not tested

### #8110

Selecting a gateway model for external summaries saves the positive effective context window from provider.EntryOf when the model entry lacks one
New recipes, new models and existing empty/options-only entries are covered; explicit windows, including zero, and all unrelated options remain unchanged
Unknown windows are not invented, and switching to a user-owned recipe preserves both its options and fallback targets
The old save path failed the new fixtures with missing contextWindow values
The independent review passed 3 top-level tests, 10 tests and subtests, with no failures or skips (`r4-8110-main-review.jsonl`); the same selection passed race checking five times, and Windows/Linux library vet passed
The reporter's diagnosis is credited; tests use only temporary configuration and the internal save path, without triggering biliReload or a real million-token request
Existing records are filled when selected and saved again, not rewritten in the background

### #7425

Ported wizardpc-com's three commits (`0a3d13a28ba96105439becbcf9ec434f41d3cd62`, `90c6a995dc0c802290b7fae2d67e6a99d964c617`, `928d3444594308a43969f15986f8d6a1e1c12bc8`) with their authorship
Codex Responses Session groups use the session and native thread for provider/account/model affinity and rule decisions, preserving a healthy fallback across transcript replacement while separating child threads
Successful rule decisions are saved with affinity and restored for a matching native turn; changed effort, rules, classifier instructions or classifier fallback chains cause reevaluation
Sealed child tasks with a named parent can only use that parent's recorded key/account, including when the child lacks a usable thread ID
Five of the six author tests failed on the base; review then exposed two missing configuration-hash inputs through real Handler requests, and repaired them
The worker's final 21 top-level tests, 40 tests and subtests passed with and without race checking; Windows/Linux gateway vet passed
The independent review passed 14 top-level tests, 26 tests and subtests with no failures or skips (`r4-7425-main-review.jsonl`), including temporary-file restart, rules, compaction-shaped transcript replacement, thread/session boundaries and sealed-account refusal
Integration preserves the prior agy search-history request field alongside the new thread fields, and retains the current ruleIntent/by/cold/keepsMember logic
All upstreams are loopback fixtures; no live Codex compaction, real provider or user gateway restart was performed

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

### Batch 3: #6132, #8112, #6833, #8110, #7425

Tested production head: `ec45505c20eca6d59b3ca91d367edd2426f58faa`
The following documentation commit changes no production or test code

- Selected integrated Go regressions: 50 top-level tests, 323 tests and subtests, 0 failed and 0 skipped across gateway, gui, claudetui and library (`r4-batch3-final-regressions.jsonl`)
- The selection also repeats the already delivered #7937 search-history regressions because its IR field shares the integration conflict with #7425; it does not count as another delivered issue
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch3-windows-vet.log`, `r4-batch3-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch3-linux-vet.log`, `r4-batch3-linux-build.log`)
- Changed Go files: gofmt -l printed nothing; base-to-head and working diff checks passed
- This batch changes no GUI assets, and the GUI selection includes the core script budget

These checks are selected local regressions, not a full repository suite or real vendor/client validation

### #7667

The updater exposes a clicked request and its manual download as shared state, so a second window shows progress and cannot start the same action from its badge
The counter is protected by the updater mutex and released on every handler exit; failed and cancelled updates restore controls, while automatic background downloads retain their prior display
Existing occasional actions move unchanged to a lazy module to retain the core script budget
Both the synchronous and later asynchronous state losses failed on the original code
The independent review passed 5 top-level Go tests, 9 tests and subtests, and 6 primary browser cases; the worker's same Go selection passed race checking and its final two-engine, five-language matrix passed 22 cases
Two initial adjacent WebKit visibility failures were investigated: the badge was logically visible with its entrance animation still at zero width, and foregrounding its page resumed the animation
The fixture now waits for logical readiness, foregrounds the page, then retains the original 5-second visibility assertion and adds cleanup on failure
The final four adjacent files passed 75 cases, and an independent final WebKit run passed 18 cases (`7667-main-adjacent-cause-review.log`)
Removing the foreground helper in an isolated diagnostic did not reliably reproduce the failure; those passing diagnostic logs are not presented as red tests
No real installer, client, gateway restart or native WebView2 was used

### #6943

Romanroad6's reported cause was checked against OMP v18.20.3 source: an omitted provider auth mode forces OAuth shaping for a custom Anthropic model, whereas explicit apiKey leaves it unset
Generated keyed providers now write auth: apiKey, including image-enabled loopback and LAN-address providers; keyless providers retain auth: none
Connecting and syncing a legacy missing-auth configuration failed with the old production code, alongside the image and LAN boundary fixtures
The independent review passed 8 top-level tests, 10 tests and subtests with no failures or skips (`r4-6943-main-review.jsonl`), and the worker's same selection passed race checking and Windows/Linux package vet
The reporter is credited in the commit; all checks use temporary HOME and YAML files, without running real OMP, Factory, WSL or vendor requests

### #8118

The existing GMI Cloud preset and icon were absent from the English, Chinese and Japanese import builders and the landing preview's preset map
The six original Chromium language/width cases failed because the option was missing; after adding it, the independent integrated run passed 14 browser tests and subtests across Chromium and WebKit at 1100px and 420px
Each case selects the preset, fills a fixture key and models, clicks the real Try link, and checks the preview name, loaded icon, complete app link and hidden key
The 12 actual generated links were then consumed by production ParseImport in a temporary review test, with all 12 subtests passing (`r4-8118-main-actual-links.jsonl`); the repeatable committed two-test native selection also passed
Both exact site index checks passed after the exported index writer regenerated docs-index.sums; no search content changed because only the script's preset array changed
The narrow WebKit preview was visually reviewed, and Windows/Linux provider package vet passed
The external-app automatic handoff alone is suppressed in browser fixtures; no real app launch, vendor request or deployment was performed

### #6737

Only the machine-generated source-owner, repository and group suffix is lowercased, so an otherwise lowercase skill name remains acceptable to DSH after disambiguation
Collision checks use the normalized name, including unlisted occupied directories and numeric fallbacks; the original name and source metadata keep their case
The corrected loopback archive fixture failed twice on the old code with uppercase aliases; an earlier local-folder fixture was rejected by the existing folder-collision policy and is not counted as end-to-end red evidence
The independent review passed four exact tests (`r4-6737-main-review.jsonl`), covering actual archive import, library and fake DSH projected SKILL.md files, reinstall, update, sync and collision boundaries
The same selection passed race checking and Windows/Linux library vet
Saved aliases retain their name by source identity; users must remove and reimport an old uppercase alias to regenerate it, with no automatic migration promised
The reporter is credited; no real DSH, remote repository or live configuration was used

### #7571

Existing Volcengine Coding/Agent regions, Tencent plan regions and four Alibaba Token Plan presets read their own plan catalogs before the paid API metadata
The documented fallback models remain available, newly listed plan text models are added, and paid-only fallback-catalog models are not exposed as plan members
Eleven zero-priced membership catalogs are excluded from price lookup; Tencent Token Plan's actual nonzero prices remain usable, while user price overrides retain precedence
The saved fixture's 22 complete model records from 17 providers were independently compared with the captured models.dev response and matched exactly
Review reproduced two additional errors before fixing them: global model limits overwrote plan-specific limits for unfetched fallback models, and a user-chosen plan catalog gained unrelated preset fallback models
The final implementation decorates fallback limits before global defaults and restricts fallback merging to the selected preset region's complete default catalog list
Explicit region image input and fetched live limits retain precedence
The independent final selection passed 16 top-level tests, 24 tests and subtests, with no failures or skips (`r4-7571-main-final-review.jsonl`); the same selection passed race checking and Windows/Linux provider vet
MiniMax's current pay-as-you-go presets remain paid-only, absent supplier presets were not added, and no real vendor calls, purchases or clients were used

### Batch 4: #7667, #6943, #8118, #6737, #7571

Final production head: `7db8e9d10a40c82c406301e8b1c7ddc52aca72fc`

- The initial integrated selection at `8fd75727766096c22682ce2c96a0bda13e42fe04` ran 35 top-level tests and 49 tests and subtests; 48 passed, with no skips, and only TestCoreScriptBudget failed (`r4-batch4-final-regressions.jsonl`)
- Combining the new shared update behavior with an earlier UI fix made the scripts 8 bytes over the unchanged 1288100-byte limit
- The final #7667 commit removes a redundant truthiness branch after the same response's falsy early return; no budget or behavior was changed
- TestCoreScriptBudget then passed at the final head (`r4-batch4-budget-final-review.jsonl`), and six integrated Chromium/WebKit update cases passed again, including both window directions, failure recovery, download progress and the web 204 reload (`7667-main-integrated-final-review.log`)
- The Go production code was unchanged by that final JavaScript cleanup, so the other 48 checks were not repeated or represented as a new single all-green run
- Integrated GMI Cloud UI: 14 tests and subtests passed; the 12 actual generated URLs passed production ParseImport; both exact site index checks passed
- Windows full-repository vet and GUI-enabled build, and Linux full-repository nogui vet and build, exited 0; both binaries were built again with the final embedded assets (`r4-batch4-*-assets-final-build.log`)
- All changed Go files were formatted and base-to-head/working diff checks passed

All browser, update and provider checks used local fixtures, without real installers, clients, vendors or a full repository test suite

### #7570

The provider editor's implicit grid rows could shrink below an iframe's reported height as Advanced expanded, placing the following fields over it
The scoped grid-auto-rows rule keeps the content height and lets the editor scroll
The final regression on old CSS reproduced approximately 149px of overlap through the actual sandboxed pagebridge; an earlier bridge-loading timeout was fixture setup, not red evidence
The independent full selected browser file passed 44 tests and subtests, representing 40 scenarios in Chromium/WebKit, five languages and wide/narrow layouts (`7570-main-review.log`)
It opens from the Providers row, waits for the iframe to report 180px, samples real animation frames, closes Advanced, clicks the iframe's own resize button to reach 280px and opens again with reduced motion
The reviewed narrow German screenshot retains separate panel and Advanced rows; existing unrelated horizontal overflow is not claimed repaired
Windows/Linux GUI vet and nine related text/navigation guards passed
The Safari 15 CSS source guard still reports six existing selector incompatibilities on both base and fix; this failed guard is not represented as passing
No real plugin, native WebView, installer or client was run

### #7040

Positive generated Claude compaction values now fall within the client's accepted 100000–1000000 range; zero and negative sentinels remain unchanged
This prevents a 64K per-model value from being ignored in favor of a much larger top-level default, using the first option proposed in the issue
It cannot express a threshold below 100K or guarantee a 64K model is safe at 100K
Four new tests failed behaviorally on the old code, including actual per-model and top-level configuration writes
The independent review passed eight exact tests (`r4-7040-main-review.jsonl`), including repeated sync, unchanged saved source values, user-owned entries, Tune readback and the single-model environment path
The same selection passed race checking and Windows/Linux agent vet
The reporter's schema evidence and diagnosis are credited; no real Claude client was run, and user-owned out-of-range entries are intentionally not rewritten

### #6595

Messages stop metadata now follows the decoder, collector and renderer when a stream-only plugin account serves a buffered request
The exact stop word, including empty string versus null, survives; pause_turn and model_context_window_exceeded retain their distinct Messages reasons
A later stop or synthesized tool ending wins over earlier metadata, and Chat-shaped aliases keep the existing protocol mapping
The original code lost five leaf cases, including the reported stop_sequence response and rebuilt Messages SSE
The independent review passed 10 top-level tests, 40 tests and subtests with no failures or skips (`r4-6595-main-review.jsonl`), and the worker's same selection passed race checking and Windows/Linux package vet
The fixture enters the real attempt path with a stream-only PluginForTest account and raw SSE over an in-memory transport; no Bun host, Bedrock account or real vendor was used
The original report's diagnosis is credited to roeseth

### #7137

Junwei Huang's original 9908096e70ada7da99bd73428229b13ad7ad9654 was ported with authorship retained and adapted to the current router APIs
WSL routers live under the distro store, use distro-native links and Linux paths, and retain manual invocation stubs, Claude commands and Read rules
The router is published before removing direct links; failed publication or blocked restoration keeps the available skills, and edits through the router still synchronize back
Both new regressions failed on the old code; the independent review passed 18 exact tests with no failures or skips (`r4-7137-main-review.jsonl`)
Those checks cover enabling/disabling, path consumption, edit sync, unticking and cleanup, write failure/retry, user files, shared/native skills, manual commands, Unicode description limits and code.js
The two new regressions passed race checking; Windows/Linux agent and library vet passed
An initial strengthened fixture wrongly treated WSLOpen as a Linux-path translator; its failure is retained, and the corrected FakeWSL mapping passed both ordinary and race runs without production changes
All checks used temporary HOME and FakeWSL, without starting a real distro or client

### #5144

Anankequ's d2015b70a9136fdf9b6d6ba03861e5324de818d3 was ported with its authorship retained
The existing compact switch rules now include credits-first and credits-last on Usage, Providers and the tray panel: 28x16 tracks, 12x12 thumbs and 2px insets in both states
The original CSS failed the rendered 32x19 versus 28x16 assertion; the worker's two-engine, five-language interaction matrix passed ten cases, including actual settings requests and mutual exclusion
The initial integrated browser run passed 62 of 64 tests and subtests, with two WebKit cases timing out on initial Providers clicks; a focused diagnostic passed zh-TW but failed de on the panel tab click
Instrumentation observed initial clicks before load.done and fresh-provider redraw completion; adding startup-readiness waits preserved all geometry assertions and the original 5-second click deadline
The final worker matrix passed 10/10 (`5144-green-ready-matrix.log`); this supports the fixture improvement without claiming the intermittent WebKit timeout's exact cause was proven
The independent final integrated check passed both previously failing WebKit zh-TW/de cases (`5144-main-ready-review.log`), with no failures or skips
An adjacent panel-fold assertion formerly compared a dynamic set of overflowing nodes; it now compares persistent scroll surfaces, and an injected 40px scroll failed the updated assertion
Panel-fold passed all ten integrated cases, while the independent reset/credit neighbors passed sixteen cases; text/navigation guards, core budget and Windows/Linux GUI vet passed
No native WebView or real account was used

### Batch 5: #7570, #7040, #6595, #7137, #5144

Tested production head: `ec0d539476b7b106bd864178bb0b371dad3d09c0`
The subsequent 5144 readiness commit changes only a browser test fixture

- Selected integrated Go regressions: 39 top-level tests, 82 tests and subtests, 0 failed and 0 skipped across agent, gateway, library and gui (`r4-batch5-final-regressions.jsonl`)
- The selection repeats #6822's router-summary boundaries because the WSL router port changes the same file; it is not counted as another fix
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch5-windows-vet.log`, `r4-batch5-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch5-linux-vet.log`, `r4-batch5-linux-build.log`)
- The first browser run passed all 44 provider-panel tests/subtests and all 10 panel-fold cases; the two initial Codex credit fixture failures and their follow-up are recorded above
- The final readiness-only fixture commit passed both prior failures independently; the unchanged production assets were not rebuilt again
- Base-to-head and working-tree diff checks passed

No full repository test suite, real vendor, native WSL distro, native WebView or real client was exercised

### #6105

Harzva's 86ef180a0dfad275a8a05a519e2e31c68cd7491c was ported with authorship retained and the current directory-identity deduplication preserved
SyncCatalog refreshes existing managed lists in sibling Codex homes and bounded accounts containers, while credential/session discovery retains its prior scope
Each home keeps its native model metadata, unknown fields, own effort and selected model's first-page placement; only the managed catalog changes
Custom/remote lists, active profiles, missing or malformed lists, redirected files and hard links are left alone
Two actual catalog-consumer tests failed on the old code; the independent review passed 13 top-level tests, 25 tests and subtests, with no failures or skips (`r4-6105-main-review.jsonl`)
The worker's eleven-test agent selection passed race checking, and Windows/Linux vet passed for agent, appdir, codexcat and edit
The separate Unix unreadable-file test was skipped on Windows and is not counted as runtime coverage; symlink and hardlink cases ran and passed
No real Codex process, secondary-account fetch, live configuration or native Linux/macOS runtime was used

### #4211

Image and video handlers collect the final provider's allowed reply headers from sendWith, and direct OpenAI-shaped video downloads use the existing filter
Provider fallback and serial key changes clear stale headers; native video downloads retain the status API's metadata instead of trusting an arbitrary asset URL's headers
The original code failed all twelve primary leaf cases for missing request IDs and listed headers
Independent review found that clearing the collector inside every sendWith would erase successful images' headers when a later parallel branch received no reply
That case was reproduced before moving the reset to serial key boundaries; a mutex protects concurrent collection
The first independent review passed eleven top-level tests, 33 tests and subtests (`r4-4211-main-review.jsonl`), but a further partial-success check found that a discarded HTTP400/500 or malformed/empty HTTP200 reply could still overwrite the successful image's headers
Those four cases failed on the first commit; each drawing now has a separate collector, and aggregation chooses the first branch contributing an image, or the first returned error's branch when all drawings fail
The final independent header review passed thirteen top-level tests, 45 tests and subtests, without failures or skips (`r4-4211-followup-main-review.jsonl`); five additional Chat/Gemini/CodeAssist/Ark caller regressions also passed (`r4-4211-callers-main-review.jsonl`)
The worker's four concurrency tests ran twenty times under race, with 260 leaf passes, and Windows/Linux gateway vet passed
Actual handlers cover image generation/edit, video create/status/content, success and rejection, fallback ownership, forbidden fields and native status-versus-asset metadata
Muse's identical context propagation was reviewed and statically checked; its Bun-host fixture was deliberately not launched
All requests used loopback or intercepted HTTP fixtures; no real generation, plugin host or vendor request was run

### #7164

Following iamhucong's report and diagnosis, Pi model entries no longer advertise stateless prompt-cache warming when the actual provider identity is agy-cli or a ready group member uses it
This includes forced protocols, nested/mixed groups and plugin identities renamed after a collision; an ordinary HTTP provider merely named agy-cli keeps its existing cache settings
The existing member cache remains in use, and adding or removing the stateful member invalidates the generated metadata through the real Sync/models.json writer
Three primary tests and the three forced-protocol subcases failed on the old implementation
The independent review passed nine top-level tests, twelve tests and subtests, without failures or skips (`r4-7164-main-review.jsonl`); the worker's matching race run and Windows/Linux agent/provider vet also passed
The existing zero-extra-parse budget is unchanged
No real Pi/agy process, warm timer, vendor 409 or billing validation was performed

### #7104

p1ac4's report identified the legacy field the old Lody consumer reads
Generated Codex catalog entries now include additional_speed_tiers=["fast"] only when their final service_tiers include priority
Keep refreshes this generated metadata without dropping unrelated user fields, and changing a group's members removes stale Fast capability
Three old-code tests failed across the catalog generator, actual agent writer/Sync and public desktop catalog; all ten independently selected regressions passed with no failures or skips (`r4-7104-main-review.jsonl`), as did the matching worker race selection and Windows/Linux three-package vet
The pinned Lody consumer function from c8fd16652b55c226329fb43d58f5419798fa541b was executed against real generated catalog fields: its priority-group assertion failed before the change, and all three checks passed afterward
Codex rust-v0.169.1 still forwards this deprecated field, while newer Lody already supports serviceTiers as a fallback; this change restores compatibility with the reported older consumer
No real Lody/Codex process or actual service-tier billing was tested

### #5512

Skill names now have their own ellipsis span, allowing status tags to wrap without being hidden in the name's clipping box
The list measures actual row heights and updates its placeholders after wrapping or resizing; the existing list manager loads with Library as a separate module without increasing the core-script budget
Review rejected both a CSS-only change and a fixed-height follow-up because they still clipped tags vertically
It also found failed-module caching and late loading continuations after leaving the page; a new browser regression failed all three lifecycle scenarios before adding retryable module loading and visit checks
The independent integrated browser run passed 68 tests and subtests in Chromium and WebKit, with no failures or skips (`5512-integrated-main-review.log`): five languages, four widths, saving/reopening, 150-row wheel scrolling, resizing, filtering/folding and failed/delayed loading
Narrow German/Chinese and wide English screenshots were inspected
The old wide-sidebar reopening fixture also failed on the unchanged base because clicking the current Library heading folds navigation; it now returns through Providers while retaining its original row-identity and content-refresh assertions
The core-script budget and Windows/Linux GUI vet passed; no native WebView or real backend was used

## Sixth batch verification

Production head: `260822b30759b65de68190d31fdac556fb5937a8`

- Selected integrated Go regressions: 49 top-level tests, 96 tests and subtests, zero failed or skipped in codexcat, agent, gateway and gui (`r4-batch6-final-regressions.jsonl`)
- Two appdir tests omitted from that initial package selection were then run on the same head, both passing (`r4-batch6-appdir-final-regressions.jsonl`); the combined selection covers all 51 reviewed top-level tests and 98 tests and subtests
- Integrated Chromium/WebKit checks: 68 tests and subtests, zero failed or skipped (`5512-integrated-main-review.log`)
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch6-windows-vet.log`, `r4-batch6-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch6-linux-vet.log`, `r4-batch6-linux-build.log`)
- Base-to-head and working-tree diff checks passed

No full repository test suite, real vendor or desktop client was run

### #5736

Same-protocol Anthropic and Responses streams now use the existing 1..1024-token probe policy when output was spent and the upstream ended cleanly without a native terminal
The appended native max_tokens/message_stop or response.incomplete preserves the response identity, metadata, completed items and sequence
Review found and reproduced false completion for missing starts, half-events, unfinished Responses items and open Anthropic blocks; those cases keep their cut/error behavior
Capture is bounded by one MiB of cumulative input JSON, and cancellation, read errors, explicit stops, empty replies, uncapped/large requests and native Gemini are excluded
Ten positive handler cases failed before implementation; later review boundary failures were retained as separate red logs
The independent final run passed eighteen top-level tests, 64 tests and subtests, with no failures or skips (`r4-5736-main-review.jsonl`); the identical worker race selection and Windows/Linux gateway vet passed
The existing ordinary-cut fixture now requests 2048 tokens so it continues to test a non-probe request
No real client or vendor was called

### #4045

The masking detail view now puts a visible explanation beside unavailable Original/Side-by-side choices and associates it with both disabled buttons through title and aria-describedby
The wording covers unavailable text without assuming that every failed request means a restart; values still in memory retain the original reconstruction path
The missing explanation failed on the old code; the independent integrated browser selection passed all 22 checks without failures or skips (`4045-main-review.log`)
Coverage includes five languages, missing original records, HTTP503 reads, restored values, real view clicks, narrow layout and the existing restart explanation
The worker's eight translation checks, core-script budget and Windows/Linux GUI vet passed; narrow German and Chinese screenshots were inspected
No native WebView or live remote service was tested

### #4774

The key balance path resolves nonzero monthly credits through the existing shared plan cache before treating them as dollars
Go, GOAT, Pro and unknown plans contribute purchased/free dollars only; known dollar plans retain their monthly dollars, and a lone numeric zero remains $0 without a subscription lookup
The original consumer tests reproduced mixed units ($46.20 instead of $5.00), and a review boundary reproduced an unknown plan's lone zero incorrectly becoming no balance
The independent run passed ten top-level tests, 27 tests and subtests, with no failures or skips (`r4-4774-main-review.jsonl`)
It covers inline and missing plans, shared and stale cache, failed subscription/credit reads, only-monthly amounts, custom Balance URL and neighboring quota cards
The same worker selection passed race checking; Windows/Linux provider vet, formatting and diff checks passed
All HTTP calls were intercepted in memory or served on loopback; no live Command Code key was used

### #4789

The Claude import warning now distinguishes renewable sign-ins from setup-tokens in all five languages, using the generic two-case wording allowed by the issue
The original warning failed the setup-token regression before implementation
The independent integrated Chromium/WebKit run passed all eighteen cases with no failures or skips (`4789-main-review.log`), covering five languages, 380/900px forms, actual import clicks, unchanged posted bytes and neighboring Codex access-only behavior
The worker's eight text guards, unchanged script budget and Windows/Linux GUI vet passed; narrow German and Chinese screenshots were inspected
No live Anthropic account or native WebView was used

### #6739

The mirror value now uses the existing data-unrolls marker so click hold follows its row instead of a value that recenters as the input opens
The old production code reproduced scrollTop changing from 180 to 178 in a 420x560 viewport
The independent integrated Chromium/WebKit selection passed 42 tests and subtests without failures or skips (`6739-main-review.log`)
The new matrix uses real wheel and pointer input in five languages, with add and existing-mirror change, nonzero scroll, stable row positions, Cancel and no writes on opening
Neighboring checks cover 900/420px descriptions, invalid URLs, saving, removing and GitHub retry; the worker's eight text guards, unchanged script budget and Windows/Linux GUI vet passed
German WebKit and Chinese Chromium screenshots were inspected; no real update or download was started

### Batch 7: #5736, #4045, #4774, #4789, #6739

Tested production head: `017e30c2cd8ee496e8a8d4c83fab16a93c386fd3`

- Selected integrated Go regressions: 29 top-level tests, 92 tests and subtests, zero failed or skipped across gateway, provider and gui (`r4-batch7-final-regressions.jsonl`)
- Independent integrated Chromium/WebKit checks: 22 masking, 18 import and 42 mirror cases, all passed without skips; each ran after its corresponding changes were integrated
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch7-windows-vet.log`, `r4-batch7-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch7-linux-vet.log`, `r4-batch7-linux-build.log`)
- Script budget, formatting and base-to-head/working diff checks passed

No full repository suite, real vendor, native desktop client or real download was exercised

### #5172

Project views report the nearest ancestor with a .git marker, matching dsh's actual lookup, and explain why a repository subfolder cannot receive local dsh skills
Skill and skill-only plugin chips block new unreachable assignments; old selections remain removable, other agent edits preserve them, and removal blocks re-addition before the pending save answers
The bulk picker excludes the unreachable agent, while repository roots and globally available dsh skills remain usable
The old code failed the three child-root cases; review also reproduced locked old choices, the plugin bypass and pending-save re-addition before fixing each
The independent run passed six top-level Go tests, thirteen tests and subtests (`r4-5172-main-review.jsonl`), and the original pinned dsh 0.2.1-rc.5 lookup passed against all seven resulting project views (`5172-main-consumer-review.log`)
The integrated browser/text run passed 48 of 49 checks: all new Chromium/WebKit cases across five languages and 1180/420px, plus project plugin/scope/menu neighbors and translation guards
Its only failure was the navigation-timeout guard finding the earlier #8118 popup missing an explicit navigation timeout, not a dsh behavior failure
That test configuration was fixed separately in #8118 follow-up `33b9a4e8e04bb94f22ccd08c40fb5f0eafccd173`, without changing its 5-second interaction timeout; the guard and all fourteen GMI preview tests/subtests then passed (`8118-navigation-review.log`)
The worker's same Go race selection, Windows/Linux library/gui vet and original 49-case UI run passed; no real dsh client or WSL distro was started

### #6970

Built-in manually selected speech, transcription, embedding and rerank models now leave chat exposure based on their original model id, while plugin-declared output behavior, native-audio chat and unknown chat models stay intact
Their own APIs still resolve bare ids; local aliases are classified by their original id in Quick check and sent to native endpoints and request bodies using that id, retaining local route identity
The original models-list consumer failed before implementation; review then reproduced lost bare routes, alias misclassification, the wrong native speech endpoint and alias ids sent to embeddings/rerank upstreams
The independent final run passed twenty top-level tests, 33 tests and subtests with no failures or skips across provider and gateway (`r4-6970-main-review.jsonl`)
It includes actual /v1/models, Vertex and AI Studio speech, embeddings, rerank, transcription and pipeline-check requests; the worker's eight-top-level race selection passed 21 tests/subtests, and Windows/Linux package vet passed
All upstreams were local fixtures; no Bun host, vendor account or real client was exercised

### #4484

The sticky provider footer lets clicks pass through its empty space while its buttons remain active, keeping the existing layout
The old CSS failed a real last-row click in WebKit at 440px; the existing remote-magpie test now also uses an actual click instead of dispatching an event
A delayed endpoint-module callback now checks the editor draft identity before creating its fields, fixing a separately reproduced page error after closing the editor
The independent integrated browser run passed 25 exact checks without failures or skips (`4484-main-review.log`): Chromium/WebKit, five footer languages, delayed modules, remote-magpie saves, discovery and navigation deadlines
Combining the batch exposed a six-byte core-script overrun; the delayed fields now use an inert template placeholder instead of a hidden element, retaining the identity guard, and all 25 integrated browser checks passed again (`4484-budget-integrated-ui.log`)
The final test-only follow-up explicitly reopened the editor and verified Models URL, media URL and media format controls replace that placeholder; both independent engine cases passed (`4484-final-fields-review.log`)
All new interaction waits retain the standard five-second deadline; the worker's script budget, Windows/Linux GUI vet, syntax and diff checks passed, and narrow screenshots were inspected
This used Windows headless browser fixtures, not native Linux WebKitGTK or real provider accounts

### #4591

Pi-family session parses retain per-date/provider/model token shares through clone, disk cache and incremental append, with parser versions raised for Pi, Raft, Cindy and omp
Sessions listing, session summaries, daily totals and their price caches use those shares, following Usage's explicit full-model user price, maker price and exact provider/catalog fallback order
The same-file omp consumer failed on the unchanged base; review also reproduced and corrected Kimi membership precedence and Cindy's imported gateway being treated as a native provider
The independent integrated selection passed 22 top-level tests, 31 tests and subtests without failures or skips (`r4-4591-main-review.jsonl`), covering unknown/unlisted/unpriced entries, mixed providers, user zero/nonzero overrides, cache invalidation, stable summation and zero-token model state
The final worker race selection passed six tests repeated three times; an earlier run exposed an unnecessary fixture timezone mutation, which was removed before the passing run
Windows/Linux vet passed for sessions, usage, CLI and TUI; all checks used local session/catalog/settings fixtures, without live clients or vendors

### #6750

Ported EaveLuo's original `0df453ab1be1cb427b3f746d87b7efa30700bfc5` with its Author and date, adding explicit --from-lock and the corresponding RPC while ordinary updates retain timestamp proof and edit protection
Candidates require a shared-folder source or a recorded hand-over from it; arbitrary sources and library-created names are refused, and lock/source/home/real-folder identity is checked before fetching and again before applying, including with replace-edits
The real old CLI rejected the new flag, while the ported patch failed ownership, arbitrary-source, drift and CLI-error checks; its neighboring GUI Gone conversion was restored after a real HTTP 400 regression
The initial independent integrated run passed eleven top-level tests, twenty tests and subtests (`r4-6750-main-review.jsonl`); the final follow-up passed three top-level tests, nine tests and subtests (`r4-6750-main-review-extra.jsonl`)
Follow-up mutations demonstrated both the apply-time lock check and missing-candidate state assertions: a sibling-only source cannot mark a local skill Gone or add a check record, even if the lock or folder changes during the fetch
The worker's relevant race selections and Windows/Linux package vet passed; no GUI button was added, and no live GitHub update or real skill folder was touched

### Batch 8: #5172, #6970, #4484, #4591, #6750

Tested production head: `4f6519db7d6801ddfa30d76755f30860db77c2b3`

- Final selected integrated Go regressions: 61 top-level tests, 103 tests and subtests, zero failed or skipped across library, CLI, GUI, provider, gateway, sessions and usage (`r4-batch8-final-regressions.jsonl`)
- The initial combination passed 102 of 103 checks and exceeded the unchanged core script budget by six bytes; the placeholder follow-up fixed that limit, and the complete same selection then passed, with the first log retained as `r4-batch8-before-budget-regressions.jsonl`
- Independent integrated browser checks and the pinned dsh consumer are recorded per issue; the final provider placeholder rerun passed all 25 browser checks without skips
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch8-windows-vet.log`, `r4-batch8-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch8-linux-vet.log`, `r4-batch8-linux-build.log`)
- Formatting, unchanged script budget and base-to-head/working diff checks passed

No full repository suite, live supplier, real desktop client or real skill update was exercised

### #5764

Streamed reply-loop notices use the conversation's English, Simplified/Traditional Chinese, Japanese, Korean or German, retaining protocol error events and surviving a reasoning re-ask
The notice describes observed repetition without naming the product or a vendor's limits; peer recognition accepts the localized loop structure and the old specific English prefix
All 24 real language/protocol consumers failed on the old notice; review also reproduced eight vendor quota errors misclassified by a generic new prefix before tightening it
The independent integrated run passed fifteen top-level tests, 55 tests and subtests without failures or skips (`r4-5764-main-review.jsonl`), covering four protocol handlers, Chinese reasoning re-asks, text before the loop, disabled guards, mid-line cuts and ordinary error classification
The final worker race selection passed seven tests repeated twice, including 80 subtest executions, and Windows/Linux gateway vet passed
All upstreams were local fixtures, with no live provider, client or plugin host

### #5352

The group editor offers embedding, rerank, speech and transcription models separately from chat, preserving fetched, preset, remote and manually selected names and aliases
Explicit plugin chat declarations win over name heuristics, while disabled providers, unchecked models and Select none do not become ready candidates
Literal media ids such as `rerank:high` keep their suffix through save and actual gateway fallback; a joint consumer test additionally verifies alias resolution with the separately delivered #6970 fix
The original API and UI failed to offer media, and further red tests exposed plugin misclassification, unavailable choices and suffix loss on the wire
The independent integrated run passed sixteen exact Go tests across gui, provider and gateway (`r4-5352-main-review.jsonl`) and 32 browser/text checks (`5352-main-review.log`), including Chromium/WebKit, five languages, two widths, real select/check/save/reopen actions and neighboring image selection
The worker's fourteen-test race selection, final boundary race rerun and Windows/Linux package vet passed
The first integrated run encountered the combined #5206 script-budget overrun; that log remains as `r4-5352-first-review.jsonl`, and the same exact selection passed after #4187 moved page descriptions to the existing lazy module
No real provider, client or native desktop runtime was used

### #5206

Ported hoomoli's original `354b446bebfaede41364c77bfd6001a2ff465a48`, preserving Author and date, into the current README reader including cache, localization and installed paths
The selected release's published date precedes annotated-tag or lightweight-tag dates; only an unpinned source uses latest release or the first returned tag, and failures retain existing fallback data
All optional metadata requests share one four-second context; a deliberate per-request timeout mutation failed the virtual-clock consumer test
The old reader returned no date, and the old browser displayed the newer listing push date instead of the selected release date
The independent final integrated selection passed nine top-level Go tests, twenty tests and subtests (`r4-5206-main-review.jsonl`); the first run's 38-byte combined budget failure is retained as `r4-5206-first-review.jsonl` and resolved by #4187's lazy module move without raising the budget
The integrated browser run passed 22 tests/subtests across Chromium/WebKit, five languages and 980/440px (`5206-main-review.log`), including install requests, reopening, date fallback and no external fetches
The worker's same Go selection with race and Windows/Linux package vet passed; GitHub responses and installation requests were local fixtures, not live services

### #4187

Plugin page descriptions disclose hooks and valid local services that can read local files, including agent sessions, alongside the page API grants in both CLI output and the Installed page
The information comes from static manifests without starting a host, remains visible before enabling and after disabling, and does not attribute access to missing or invalid declarations
Page-only descriptions keep their previous wording; the existing wrapping style makes the complete disclosure readable in a narrow window
The old CLI printed reads nothing and the old GUI lacked host metadata; removing wrapping also produced a real visibility failure
The independent integrated Go run passed seven top-level tests, 24 tests/subtests (`r4-4187-main-review.jsonl`), including CLI output, manifest combinations, window behavior and the unchanged script budget
Eight integrated browser tests passed (`4187-main-review.log`): twenty language/width contexts with sixteen manifest combinations each, actual enable POSTs and six neighboring page, panel and action tests; the narrow Chinese WebKit screenshot was inspected
The worker's race checks and Windows/Linux package vet passed; its first neighboring browser run timed out before the WebKit panel assertion, with the original log retained and the unchanged six-case selection subsequently passing
Descriptions now live in the existing lazy plugin-installed module and loading waits for that module; this also resolves the combined script-budget limit without changing it
No real host, service, installation or desktop client was started

### #4311

A supported-level refusal of none or minimal inside a held HTTP 200 stream records the existing provider/model/upstream-protocol restriction and retries that candidate at its lowest enabled effort before delivering content
The retry stops when low also fails, preserves another explicitly allowed off value, respects errors=pass and records the actual relayed effort in routing traces
The initial six actual gateway consumer paths failed on old code; review then reproduced twelve account and business errors incorrectly learned as effort refusals before adding a narrower stream-only classifier
Explicit 401, 403, 429 and 503 errors do not change effort, while a genuine parameter refusal without status/type can still recover from the decoder's default 502
The worker's final normal and race selections both passed eight top-level tests and forty subtests, including native Chat/Responses and translated Chat/Responses/Messages paths, subsequent requests, already-delivered text/calls and low refusing too
The independent integrated run passed the same eight top-level tests and 48 tests/subtests without failures or skips (`r4-4311-main-review.jsonl`)
Windows/Linux gateway vet and formatting checks passed
The first race attempt failed in the linker because D: was full before tests executed; it was rerun successfully after reclaiming old rebuildable task binaries, retaining the failed log
All upstreams were loopback fixtures through the real handler, with no live JoyCode account, plugin host or real client

### Batch 9: #5352, #5206, #5764, #4187, #4311

Tested production head: `d6018f5c36cf1e479cc37cae8f4063de18fa72b9`

- Final selected integrated Go regressions: 53 top-level tests, 161 tests and subtests, zero failed or skipped across gui, gateway, provider, plugin and CLI (`r4-batch9-final-regressions.jsonl`)
- Integrated browser checks: all 32 media-selection checks, 22 plugin-date tests/subtests and 8 plugin-disclosure/neighboring tests passed, with per-issue language, width and interaction coverage recorded above
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch9-windows-vet.log`, `r4-batch9-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch9-linux-vet.log`, `r4-batch9-linux-build.log`)
- Formatting, unchanged script budget and base-to-head/working diff checks passed

No full repository suite, real vendor, native client, plugin host or real installation was exercised
Earlier completed batches' rebuildable executables were removed when D: filled; source, validation logs, module cache and build cache were retained

### #3536

Library startup timeouts now reach Grok Build/App and Kigi as startup_timeout_sec, Hermes as connect_timeout and Crush as timeout, all in seconds, in addition to the existing Codex support
Pinned upstream decoder and lifecycle sources are recorded in [MCP startup timeouts](subsystems/mcp-startup-timeouts.md) and were independently reviewed; Crush also applies this setting to health pings, not RunTool
Encoding, drift detection, ownership, merge and editor capability use the same field selection, preserving hand-written values, tool-call limits, existing seconds-based ownership records and Codex project behavior
OpenCode's numeric v1 and object v2 timeout shapes are not rewritten by this change
The final new tests failed on old production code for all five new agents' missing startup fields and for failing to restore the library value after removal of a hand-written field
The independent integrated selection passed six exact Go tests, including actual SaveServer/Sync consumers and script budget (`r4-3536-main-review.jsonl`); the worker's five behavior tests also passed with race
The integrated browser/text run passed thirty tests/subtests (`3536-main-review.log`), including twenty editor interactions across Chromium/WebKit, five languages and 1100/390px with save, reopen, clear and layout checks
Windows/Linux library/gui vet and formatting checks passed; an earlier race linker failure due to disk space was retained and successfully rerun after space was reclaimed
Only temporary configuration and headless fixtures were used; no real agent or MCP server was started

### #4634

Direct agent and Library writers use appdir.MkdirAll with the existing Gone semantics, refusing a configured agent root whose parent disappeared while retaining first-run creation, permissions and underlying filesystem errors
The old atomic writer delegates to the same helper; actual config, profile, skill/link/copy, hooks, subagent and environment paths are covered, while audited staging, internal caches, backups and generated temporary homes retain their original behavior
The final original consumers failed in eleven child cases; independent source review found the additional Pi package install path, and both no-CLI and fake-CLI cases failed before moving the check ahead of either branch
Pi first-run installations still write the real package settings, and CLI failure preserves the error and existing packages
The independent integrated run passed thirteen top-level tests, 26 tests/subtests across agent, Library, edit and appdir (`r4-4634-main-review.jsonl`), including the earlier WSL skill-router behavior and user-owned skill boundaries after resolving the source conflict
The worker's ten-test selection with thirteen subtests passed normally and with race; Windows/Linux four-package vet and formatting passed
No real Pi installation, ACL mutation, offline disk or native WSL/client runtime was exercised

### #6640

The previous release for Settings' Since last update range is saved atomically with the current release, before advancing last-version; same-version restarts restore that range without restoring popup state
The next upgrade replaces it, downgrades show their own release, and source builds leave the release marker alone
Missing historical information is not guessed: older installations without a range marker show the current version until their next upgrade; malformed, stale, future, source-version and unreadable markers do not overwrite files
Twelve upgrade/restart combinations lost their range on the old code, and the write-failure test exposed premature advancement of last-version
The independent integrated run passed thirteen exact tests, thirty tests/subtests (`r4-6640-main-review.jsonl`), including actual API routes across Latest/Stable/Daily, in-app/external and quiet settings, multiple restarts, source-build return, next upgrade, downgrade and read/write failures
The same final worker selection passed with race, and Windows/Linux GUI vet and formatting passed
Only temporary files and a loopback notes feed were used, without calling restartToUpdate, an installer or a real client

### #6982

Request rows, decisions, failure and skipped-key captions, pending requests and previous-turn stories name a key with its provider, falling back to the provider id when its name is absent
Stage cards, Accounts and keys, and folds with an existing provider heading retain the key-only name; account identities are unchanged
The old page failed the masked-key/provider assertion in both engines, and an intermediate version failed ten fold assertions before removing repeated provider text
The final independent integrated browser run passed all 156 tests/subtests across routing-key-labels, routing-key-provider, routing-group-fold and routing-keys-fold, with no failures, skips or cancellations (`6982-main-review.log`, exit 0)
Coverage includes Chromium/WebKit, five languages and wide/narrow layouts, with live fixture events, failure/switching, prior turns, opening and preserving folds, and readable Chinese narrow-width screenshots
Six related worker browser files passed all 172 tests, and the script budget, changed JavaScript syntax and Windows/Linux GUI package vet passed
The provider fixture now closes contexts per child and waits for the initial visible frames before sending its synthetic flight; the default five-second assertions remain unchanged, and production polling was not modified to accommodate test timing
Only static assets and local API fixtures were used, not real vendors, native WebView or clients

### #6540

Noncanonical relay signatures are wrapped as marked standard base64 for Gemini's JSON bytes field and restored exactly one layer before provider ownership checks on the next request
Canonical signatures remain unchanged unless their decoded bytes collide with the mark, in which case one layer escapes them; ordinary text and same-named tool arguments are left alone
Native whole JSON keeps forwarding ordinary content incrementally, and native SSE keeps scanner context across data lines within an event, preserving comments, LF/CRLF and event boundaries without repairing malformed strings
Old production failed the strict-client round trip in four protocol/stream combinations; final original-code checks recorded forty failing test events, and all four multiline-SSE write/newline combinations failed before the follow-up repair
The root's independent run passed thirteen exact tests, 79 tests/subtests (`r4-6540-main-review.jsonl`); the worker's same final normal and race selections also passed all 79, including 36 strict-client leaves and no skips
Integration with #7293 preserved both direct camel/snake signature checks for Chat while isolating the native scanner; the independent integrated run passed twenty exact tests, 138 tests/subtests including seven IdeaLab and mixed-ownership compatibility tests (`r4-6540-integration-review.jsonl`)
Two read-only reviews checked the final implementation and conflict resolution, with no confirmed blocking findings; Windows/Linux gateway vet and formatting checks passed
An earlier race link attempt exhausted D: before running tests; the final race run completed after reclaiming rebuildable artifacts, with the failed attempt retained in the logs
All requests used temporary homes, local handlers and loopback fixtures, without a live provider, agy CLI, plugin host or real client

### Batch 10: #3536, #4634, #6640, #6982, #6540

Tested production head: `2649ba40b4b1d35938298d55a35fce6d3ff01178`

- Final selected integrated Go regressions: 51 top-level tests, 199 tests and subtests, zero failed or skipped across Library, GUI, agent, edit, appdir and gateway (`r4-batch10-final-regressions.jsonl`)
- Browser/text review: all 30 MCP timeout checks and 156 routing identity/fold tests passed, including the language and width cases recorded above
- Windows full-repository vet and GUI-enabled build: exit 0 (`r4-batch10-windows-vet.log`, `r4-batch10-windows-build.log`)
- Linux full-repository nogui vet and build: exit 0 (`r4-batch10-linux-vet.log`, `r4-batch10-linux-build.log`)
- All changed Go files passed gofmt, base-to-head and working-tree diff checks passed, and the existing script budget was retained

The selection includes #7137's WSL skill-router regressions after integrating the directory guard and #7293's IdeaLab/mixed-signature regressions after resolving the signature conflict
Each of the four Go behavior changes also has completed worker race checks as recorded above
No whole-repository runtime suite, live vendor/client, real installation, elevation or Linux runtime was exercised

## Environment and limits

Windows 11 amd64, Go 1.26.8, with the Go SDK, build cache, module cache and temporary directories on D:
Tests use temporary homes, local fixtures, fake executables or loopback servers
Only exact reviewed test selections run, avoiding tests that launch real desktop applications, installers or services
Each batch records its actual red/green tests, relevant boundary and race checks, builds and unverified behavior
No full repository suite or real vendor/client coverage is implied by a passing selected regression run
Linux vet/build checks are cross-platform compilation checks, not Linux runtime tests
