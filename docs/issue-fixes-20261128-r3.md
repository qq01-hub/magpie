# Issue fixes, 2026-11-28, round 3

Independent branches start at `e87965dcd302f62f9c11ba1c622d1cdab0bdc4d8`, except #7819, which starts at `1038298ffabb167600a2afe8ddb4a165a2794541`; only its issue-specific commits are applied to the integration branch
The integration branch is [qq01-hub/magpie:fix/unanswered-issues-20261128-r3](https://github.com/qq01-hub/magpie/tree/fix/unanswered-issues-20261128-r3)
Issue state is checked again immediately before a comment is posted

## Reviewed changes

| Issue | Behavior | Independent branch | Reviewed head |
| --- | --- | --- | --- |
| [#8068](https://github.com/yetone/magpie/issues/8068) | OpenCode's browser integration directory alone no longer counts as an installed agent; a real config file still does | [fix/8068-opencode-browser-detection](https://github.com/qq01-hub/magpie/tree/fix/8068-opencode-browser-detection) | `00e4d12856ece501f9a01787e0ae2e8214b2d099` |
| [#7165](https://github.com/yetone/magpie/issues/7165) | Azure's foreign-resource history rejection uses the existing bounded retry and refusal memory, including masked stream errors | [fix/7165-azure-foreign-seal](https://github.com/qq01-hub/magpie/tree/fix/7165-azure-foreign-seal) | `d58a42524673df8be0767ce68972d9f6c4018621` |
| [#7432](https://github.com/yetone/magpie/issues/7432) | Grok Build sessions stay distinct across affinity, plugin calls and remote gateway hops | [fix/7432-grok-session-headers](https://github.com/qq01-hub/magpie/tree/fix/7432-grok-session-headers) | `d211934fd6a177b906e8fad99e90b1a68adb2b39` |
| [#6456](https://github.com/yetone/magpie/issues/6456) | GLM Coding Plan searches call the renamed `web_search_prime` MCP tool | [fix/6456-glm-search-tool-name](https://github.com/qq01-hub/magpie/tree/fix/6456-glm-search-tool-name) | `2ad2e263141c4af33c152e794c1f9092d3103ae3` |
| [#7385](https://github.com/yetone/magpie/issues/7385) | OAuth callback ports inside a SPA fragment query are recognized, enabling the paste callback entry | [fix/7385-oauth-fragment-callback](https://github.com/qq01-hub/magpie/tree/fix/7385-oauth-fragment-callback) | `47caa25b0d18c2b9844aff99e94ecbf9a10f1957` |
| [#6614](https://github.com/yetone/magpie/issues/6614) | Hermes custom-prefixed Magpie providers match their catalog options, profile lifecycle and drift checks | [fix/6614-hermes-custom-magpie](https://github.com/qq01-hub/magpie/tree/fix/6614-hermes-custom-magpie) | `23306813e28de0c4f386c025697607f78b0a637d` |
| [#7434](https://github.com/yetone/magpie/issues/7434) | AiHubMix's exact unlimited-key sentinel is no longer displayed as an account balance | [fix/7434-aihubmix-unlimited-quota](https://github.com/qq01-hub/magpie/tree/fix/7434-aihubmix-unlimited-quota) | `578672a3d582f133f419539d0864a3bb513c42d9` |
| [#5330](https://github.com/yetone/magpie/issues/5330) | Plugin accounts are recorded under their provider identity so quota cards follow the account in use | [fix/5330-plugin-served-id](https://github.com/qq01-hub/magpie/tree/fix/5330-plugin-served-id) | `1537f03e5195906d6dbfcadfc5fe48f4e8f8a481` |
| [#7072](https://github.com/yetone/magpie/issues/7072) | Structured plugin empty replies use the bounded empty-reply retry budget in HTTP and SSE | [fix/7072-plugin-empty-reply-kind](https://github.com/qq01-hub/magpie/tree/fix/7072-plugin-empty-reply-kind) | `eb3a87c20c8a131aea6c88d7d2ce2d778b9fae9c` |
| [#7091](https://github.com/yetone/magpie/issues/7091) | MCP OAuth discovery tries path-appended AS metadata after RFC/OIDC candidates, parsing each response independently | [fix/7091-mcp-oauth-metadata-path](https://github.com/qq01-hub/magpie/tree/fix/7091-mcp-oauth-metadata-path) | `90a1fc583ec34b5762068e9480015a1a8a24da2d` |
| [#3057](https://github.com/yetone/magpie/issues/3057) | Drawer discovery advertises image output in the standard output_modalities field | [fix/3057-drawer-output-modalities](https://github.com/qq01-hub/magpie/tree/fix/3057-drawer-output-modalities) | `79ec3f010ae415443a7f79fb0d1e99acd564296a` |
| [#5229](https://github.com/yetone/magpie/issues/5229) | dsh reads and writes the last effective default-model entry, leaving metadata and other plugins alone | [fix/5229-dsh-last-effective](https://github.com/qq01-hub/magpie/tree/fix/5229-dsh-last-effective) | `be82702568901091e39013dcd2a7c02deb0d162a` |
| [#4028](https://github.com/yetone/magpie/issues/4028) | Provider imports accept single-label LAN names with ports and IPv6 literals, preserving URL validation and gateway loop prevention | [fix/4028-lan-host-url](https://github.com/qq01-hub/magpie/tree/fix/4028-lan-host-url) | `04d9c78e649e849afa926c6edd6558ce63f512b3` |
| [#2690](https://github.com/yetone/magpie/issues/2690) | Codex titles drop localized labels and read localized JSON fields with deterministic precedence | [fix/2690-codex-title-labels](https://github.com/qq01-hub/magpie/tree/fix/2690-codex-title-labels) | `9baab8957866d611b6c490a7d4e8b213168d468a` |
| [#6148](https://github.com/yetone/magpie/issues/6148) | vLLM grammar-format custom-tool refusals use the existing same-Responses-API translation | [fix/6148-custom-tool-grammar](https://github.com/qq01-hub/magpie/tree/fix/6148-custom-tool-grammar) | `2b8a1ea8e295d57fd7cfe62fae7c57c491d9b1ea` |
| [#4312](https://github.com/yetone/magpie/issues/4312) | An empty implicit DSH Web profile yields to a configured profile, while explicit leads and shared start settings keep precedence | [fix/4312-dsh-configured-profile](https://github.com/qq01-hub/magpie/tree/fix/4312-dsh-configured-profile) | `8df2ebf618aac72e5309a38397ce74dc88672f1f` |
| [#7564](https://github.com/yetone/magpie/issues/7564) | Named host and WSL OMP profiles receive Library resources in their own directories, with version-aware shared skills | [fix/7564-omp-profile-target](https://github.com/qq01-hub/magpie/tree/fix/7564-omp-profile-target) | `5546f31dbc34149c533c2ce0f3dba185849cf310` |
| [#7019](https://github.com/yetone/magpie/issues/7019) | Client-run tool search converts whole-number floats before handing the call to Codex | [fix/7019-tool-search-float-args](https://github.com/qq01-hub/magpie/tree/fix/7019-tool-search-float-args) | `4cf37fe9668a96b93715f1e8856043a16257e9e7` |
| [#2815](https://github.com/yetone/magpie/issues/2815) | Claude Code installed with Homebrew's latest cask gets its own channel's update | [fix/2815-claude-brew-latest](https://github.com/qq01-hub/magpie/tree/fix/2815-claude-brew-latest) | `b2b8ba80cf8a3406668f501c692b84a2f2b7a07e` |
| [#7431](https://github.com/yetone/magpie/issues/7431) | Qwen Code receives Library MCP servers and tool exclusions in its settings file | [fix/7431-qwen-library-target](https://github.com/qq01-hub/magpie/tree/fix/7431-qwen-library-target) | `75c2e408c2fc7d8d32ac3807e7d5f409cb13e19c` |
| [#3735](https://github.com/yetone/magpie/issues/3735) | Copied Claude fork heads no longer inflate session usage, including full parsing and cached resume | [fix/3735-claude-fork-count](https://github.com/qq01-hub/magpie/tree/fix/3735-claude-fork-count) | `85e996ea6bda4ec077942c14dd8764b472883f35` |
| [#6696](https://github.com/yetone/magpie/issues/6696) | Remote delta requires matching output content, preserving client edits and counting retained cache data | [fix/6696-remote-delta-content](https://github.com/qq01-hub/magpie/tree/fix/6696-remote-delta-content) | `2202e65de5d66070fd018a86f2602f48a30f7e97` |
| [#5221](https://github.com/yetone/magpie/issues/5221) | Explicit InternLM content-check codes are classified as refusals without broad message matching | [fix/5221-internlm-safety-refusal](https://github.com/qq01-hub/magpie/tree/fix/5221-internlm-safety-refusal) | `29a39f55ebe78daa3fbdbd3950c7526bc8ef94b8` |
| [#7563](https://github.com/yetone/magpie/issues/7563) | OMP project skills, MCP servers and plugin parts use their native project files | [fix/7563-omp-project-targets](https://github.com/qq01-hub/magpie/tree/fix/7563-omp-project-targets) | `b314126c7447fbdf7235832d2ce7fd77b4a32ac8` |
| [#2835](https://github.com/yetone/magpie/issues/2835) | Complete current-platform editor SDK caches keep Claude and Codex detected, including beside Cindy | [fix/2835-agent-host-sdk](https://github.com/qq01-hub/magpie/tree/fix/2835-agent-host-sdk) | `1418ec294bf055b40dbac5855f7ad8d571078696` |
| [#2609](https://github.com/yetone/magpie/issues/2609) | Windows update lookup follows a running executable moved away from its launch path, including long Unicode paths | [fix/2609-windows-moved-executable](https://github.com/qq01-hub/magpie/tree/fix/2609-windows-moved-executable) | `1b7ec71e3cdc059940c5b35415cf4cebc1821b39` |
| [#6064](https://github.com/yetone/magpie/issues/6064) | Plugin sign-ins asking only nonsecret prompts retain the separate API key field | [fix/6064-plugin-nonsecret-prompts](https://github.com/qq01-hub/magpie/tree/fix/6064-plugin-nonsecret-prompts) | `0a3675b2982b00826a2174c701cabd98ba1ebde0` |
| [#6710](https://github.com/yetone/magpie/issues/6710) | Git skills bind and regroup from verified source records or checkout origins without merging case-sensitive refs and paths | [fix/6710-git-skill-grouping](https://github.com/qq01-hub/magpie/tree/fix/6710-git-skill-grouping) | `a54aed801e7b38c55d06f3f5608c24f1d5502230` |
| [#3604](https://github.com/yetone/magpie/issues/3604) | Explicit LobeHub requests display their client name and color icon without adding a configurable agent | [fix/3604-lobehub-client](https://github.com/qq01-hub/magpie/tree/fix/3604-lobehub-client) | `2604c2d62db54a0aa0a46218b3f01d01e0da641e` |
| [#7134](https://github.com/yetone/magpie/issues/7134) | Kettu requests display their own name and PNG icon while retaining the original script budgets | [fix/7134-kettu-client](https://github.com/qq01-hub/magpie/tree/fix/7134-kettu-client) | `5ac4ae5e76909fdb8e6bb5fdba8d9aa6057daea0` |
| [#7430](https://github.com/yetone/magpie/issues/7430) | Synthetic model lists retain live reasoning and output limits, distinguish Infinite and carry known output into both OpenCode formats | [fix/7430-synthetic-live-models](https://github.com/qq01-hub/magpie/tree/fix/7430-synthetic-live-models) | `c12f672a94aa646b0d68ccd6be6c39d5385c5a60` |
| [#6576](https://github.com/yetone/magpie/issues/6576) | Desktop advisor aliases and tier picks resolve with the original caller, preserving key limits and subscription preference | [fix/6576-desktop-advisor-alias](https://github.com/qq01-hub/magpie/tree/fix/6576-desktop-advisor-alias) | `1d8000afe69a00a64147d77f0c916c6ca499d990` |
| [#6377](https://github.com/yetone/magpie/issues/6377) | Plugin MCP icons survive full Library reads and partial refreshes while explicit icons retain precedence | [fix/6377-library-plugin-icons](https://github.com/qq01-hub/magpie/tree/fix/6377-library-plugin-icons) | `dd038edada1ad91f0565a394b2f4315c527cac09` |
| [#6565](https://github.com/yetone/magpie/issues/6565) | Buddy usage reads only newly completed lines, retaining reply replacement, disk continuation and old-cache rebuilding | [fix/6565-workbuddy-incremental-calls](https://github.com/qq01-hub/magpie/tree/fix/6565-workbuddy-incremental-calls) | `45b6cfb32b783ee84ff2edd38966b7fda1a38eb5` |
| [#7221](https://github.com/yetone/magpie/issues/7221) | Completely shared subgroups keep their metadata and chosen paths, and their models display under the correct headings | [fix/7221-nested-group-trace](https://github.com/qq01-hub/magpie/tree/fix/7221-nested-group-trace) | `cb43fe135b1b3f9562c9ca4e2b29fc5c48947aad` |
| [#5308](https://github.com/yetone/magpie/issues/5308) | No-GUI builds refuse unusable autostart records, and Windows repairs same-directory entries without resetting disabled state | [fix/5308-nogui-autostart](https://github.com/qq01-hub/magpie/tree/fix/5308-nogui-autostart) | `04cd02e40700209a318f87c9ec94afd45aaf24df` |
| [#5227](https://github.com/yetone/magpie/issues/5227) | MCP Router carries environment references for HTTP-capable agents while direct and WSL image restrictions remain | [fix/5227-mcp-router-env-refs](https://github.com/qq01-hub/magpie/tree/fix/5227-mcp-router-env-refs) | `c2fead65b5c9f130ad6422d9f05abe469ef56f25` |
| [#7069](https://github.com/yetone/magpie/issues/7069) | A successful replacement restart preserves agent wiring, while failed restarts and explicit disconnect retain their original behavior | [fix/7069-restart-keeps-agent-wiring](https://github.com/qq01-hub/magpie/tree/fix/7069-restart-keeps-agent-wiring) | `31b7a332eca2f1b2e7aee3a7a702a858a6bb6920` |
| [#7547](https://github.com/yetone/magpie/issues/7547) | Failed non-turn Codex backend requests retain vendor details and attribution in Usage Requests and Recent calls | [fix/7547-codex-backend-failure-records](https://github.com/qq01-hub/magpie/tree/fix/7547-codex-backend-failure-records) | `825768ceaeca3192f5a79724af1c440d4cea356c` |
| [#6420](https://github.com/yetone/magpie/issues/6420) | Timestamp balance fields display in local time, reject overflowing values and preserve ordinary amounts and partial errors | [fix/6420-balance-time](https://github.com/qq01-hub/magpie/tree/fix/6420-balance-time) | `2ed20f92be9b8738f8830e036ffad128427603e1` |
| [#6725](https://github.com/yetone/magpie/issues/6725) | Dotted model versions with a context-window mark reach the normal price lookup without overriding listed variants or canonical prices | [fix/6725-dotted-window-price](https://github.com/qq01-hub/magpie/tree/fix/6725-dotted-window-price) | `7df880ae23b047951109de92d9924886baec6268` |
| [#7317](https://github.com/yetone/magpie/issues/7317) | First visible text stays distinct from output resumed after reasoning across routes, observers, usage caches and speed displays | [fix/7317-preserve-first-visible-text](https://github.com/qq01-hub/magpie/tree/fix/7317-preserve-first-visible-text) | `3b3a08cc2291383483656da2f47ba9aee6be7bb9` |
| [#7539](https://github.com/yetone/magpie/issues/7539) | Folded accounts with an exhausted primary window show available trial or secondary quota beside it | [fix/7539-fold-trial-credits](https://github.com/qq01-hub/magpie/tree/fix/7539-fold-trial-credits) | `5cb53fefcf081184250d300e21fb7e64aa6b89ce` |
| [#4651](https://github.com/yetone/magpie/issues/4651) | Cindy's native Codex sessions and usage are discovered with correct app attribution and actual-home read permissions | [fix/4651-cindy-codex-sessions](https://github.com/qq01-hub/magpie/tree/fix/4651-cindy-codex-sessions) | `e0bae827795b5ccc2b9514296a3570bb739fd0ec` |
| [#6674](https://github.com/yetone/magpie/issues/6674) | Tray allowance cards wrap more than five rings below the account name without horizontal overflow | [fix/6674-panel-rings-wrap](https://github.com/qq01-hub/magpie/tree/fix/6674-panel-rings-wrap) | `8f49d8964d037c30b74094cce14ed00417eec870` |
| [#7129](https://github.com/yetone/magpie/issues/7129) | Embedded Codex clients receive the recovered catalog tag on third-party responses, scoped to the same account and version | [fix/7129-refresh-codex-model-metadata](https://github.com/qq01-hub/magpie/tree/fix/7129-refresh-codex-model-metadata) | `0ae40b52fa9054c9eaa2612b7d3e442763871f64` |
| [#6935](https://github.com/yetone/magpie/issues/6935) | Memory search keeps its input and ancestor nodes connected during IME composition and asynchronous redraws | [fix/6935-memory-search-ime](https://github.com/qq01-hub/magpie/tree/fix/6935-memory-search-ime) | `0d69dfe7343fdb82d9ef97ebbd48a68f53da6311` |
| [#5592](https://github.com/yetone/magpie/issues/5592) | The tray aggregate displays every shared allowance window instead of stopping after three | [fix/5592-panel-aggregate](https://github.com/qq01-hub/magpie/tree/fix/5592-panel-aggregate) | `62ca0139f1988fde6f0ebf273520f94784198c3b` |
| [#6854](https://github.com/yetone/magpie/issues/6854) | Library skips another tool's bili executable and retries identity checks after transient execution failures | [fix/6854-bili-path-identity](https://github.com/qq01-hub/magpie/tree/fix/6854-bili-path-identity) | `fe67d4379e79ad7d6ece5048153b64de526eed46` |
| [#4677](https://github.com/yetone/magpie/issues/4677) | Tray tooltips keep plans and chosen names readable while masking accounts and preserving cached-reading diagnostics | [fix/4677-panel-tooltip-mask](https://github.com/qq01-hub/magpie/tree/fix/4677-panel-tooltip-mask) | `f9bcfee4260fb98f7687997529223c488771e755` |
| [#6537](https://github.com/yetone/magpie/issues/6537) | Repeated tool turns are recognized through unchanged system/developer reminders, with unknown instructions preserved | [fix/6537-detect-tool-loops-with-system-reminders](https://github.com/qq01-hub/magpie/tree/fix/6537-detect-tool-loops-with-system-reminders) | `2985f99192993cb4342f34538888977e2cadd494` |
| [#8060](https://github.com/yetone/magpie/issues/8060) | Artifact iframe navigation consumes preload once without applying the app window's offline page to a frame | [fix/8060-iframe-navigation-preload](https://github.com/qq01-hub/magpie/tree/fix/8060-iframe-navigation-preload) | `794c938646a6b6d987730124a7d2e1157cc1c6e6` |
| [#6544](https://github.com/yetone/magpie/issues/6544) | Exact repeated output blocks are detected even when earlier diverse text remains in the window | [fix/6544-detect-exact-stream-cycles](https://github.com/qq01-hub/magpie/tree/fix/6544-detect-exact-stream-cycles) | `cd5f5393420b9858774850e081689057480dc47b` |
| [#4549](https://github.com/yetone/magpie/issues/4549) | Stacked subgroup logos share a column with ordinary member logos, aligning names without widening ordinary lists | [fix/4549-routing-member-icon-slot](https://github.com/qq01-hub/magpie/tree/fix/4549-routing-member-icon-slot) | `f6ba1881931b1b05dd26b666bdede91e5594ef6b` |
| [#7946](https://github.com/yetone/magpie/issues/7946) | Each tray account shows its counted allowance, following used/remaining mode and wrapping long amounts | [fix/7946-panel-account-counts](https://github.com/qq01-hub/magpie/tree/fix/7946-panel-account-counts) | `56b03717d6bb6091222173f6fb025e4772d22dfa` |
| [#6443](https://github.com/yetone/magpie/issues/6443) | An accepted in-progress Responses interruption retains its input for continuation while excluding discarded output | [fix/6443-keep-accepted-interrupt-context](https://github.com/qq01-hub/magpie/tree/fix/6443-keep-accepted-interrupt-context) | `fe396571940272618f65a1faf01a0e67b45dfb1b` |
| [#3987](https://github.com/yetone/magpie/issues/3987) | Failed instructions and whole MCP files remain marked beside their agent after the summary is hidden | [fix/3987-library-agent-write-warning](https://github.com/qq01-hub/magpie/tree/fix/3987-library-agent-write-warning) | `0228f98bebbd30b63e7c41bf91a1e049a0d06404` |
| [#7712](https://github.com/yetone/magpie/issues/7712) | Claude's resume confirmations are dismissed without compaction and quoted local TUI failures stay outside quota classification | [fix/7712-claude-resume-dialog](https://github.com/qq01-hub/magpie/tree/fix/7712-claude-resume-dialog) | `ba7aa284c62364662220647dd7d7aa6612ca2704` |
| [#6639](https://github.com/yetone/magpie/issues/6639) | History-found Lite tools remain callable on non-Lite providers, keeping current schemas and unrelated deferred siblings | [fix/6639-keep-lite-found-tools](https://github.com/qq01-hub/magpie/tree/fix/6639-keep-lite-found-tools) | `95c6b84fd8808628832b75010b85109e62347fa2` |
| [#7819](https://github.com/yetone/magpie/issues/7819) | Saved API-key accounts are named as keys and the plugin note describes model-list-first routing without relabeling other account types | [fix/r3-7819-plugin-key-copy](https://github.com/qq01-hub/magpie/tree/fix/r3-7819-plugin-key-copy) | `c09366043e6997ffce90481fc065d659c406d31a` |
| [#7551](https://github.com/yetone/magpie/issues/7551) | Shared instructions reach each Hermes home while preserving its identity and profile isolation | [fix/7551-hermes-instructions](https://github.com/qq01-hub/magpie/tree/fix/7551-hermes-instructions) | `8d36b24bb9cfb42c231c3998ef1ce6fd9742dc54` |
| [#6731](https://github.com/yetone/magpie/issues/6731) | Memory fits an unset reasoning level to known model capabilities and leaves answer room above thinking | [fix/6731-memory-default-reasoning-room](https://github.com/qq01-hub/magpie/tree/fix/6731-memory-default-reasoning-room) | `b56b8f0d74969dc9c947028295be1f5365e1bb94` |
| [#7494](https://github.com/yetone/magpie/issues/7494) | Boot script URLs carry the serving version so an update requests new boot preferences | [fix/r3-7494-web-boot-version](https://github.com/qq01-hub/magpie/tree/fix/r3-7494-web-boot-version) | `702a10bd1f4c934dd6e3a7ca8b5d188d14d70fca` |
| [#7635](https://github.com/yetone/magpie/issues/7635) | Late icon fetch/upload results and errors cannot change a replacement editor | [fix/r3-7635-icon-request-owner](https://github.com/qq01-hub/magpie/tree/fix/r3-7635-icon-request-owner) | `04ac5987d0f28b19c71a131000bce6d293cdb599` |
| [#7485](https://github.com/yetone/magpie/issues/7485) | Saved Library routing reads avoid slow synchronization locks while retaining complete revisions and local repairs | [fix/7485-hub-reads-saved-library](https://github.com/qq01-hub/magpie/tree/fix/7485-hub-reads-saved-library) | `c553b43c0b4b0fbaa5a9272c41401ebadaef0aee` |

| [#7471](https://github.com/yetone/magpie/issues/7471) | Third-party Codex models inherit matching live official instructions while preserving relay metadata and source boundaries | [fix/7471-live-codex-relay-instructions](https://github.com/qq01-hub/magpie/tree/fix/7471-live-codex-relay-instructions) | `38b0789733c369840d1023a1719b0f600ef12b07` |
| [#2805](https://github.com/yetone/magpie/issues/2805) | Tray balance cards name their account or alias, retaining user-defined labels when account masking is enabled | [fix/r3-2805-panel-balance-account](https://github.com/qq01-hub/magpie/tree/fix/r3-2805-panel-balance-account) | `39adf58cd9f62db85847b9e25a505aeef4694b20` |
| [#5377](https://github.com/yetone/magpie/issues/5377) | Copilot image model tests use the images API and preserve image errors without retrying them as chat requests | [fix/5377-copilot-image-probe](https://github.com/qq01-hub/magpie/tree/fix/5377-copilot-image-probe) | `b9495b8e6c245211afda6ae7926c735fe838c844` |
| [#7681](https://github.com/yetone/magpie/issues/7681) | Middleware-only option updates retain the provider host without swallowing external configuration, installation or path changes | [fix/7681-middleware-options-keep-host](https://github.com/qq01-hub/magpie/tree/fix/7681-middleware-options-keep-host) | `0d04dba48a8410cbc7dc64450b3bec40c57e26d5` |
| [#7466](https://github.com/yetone/magpie/issues/7466) | Routing key rows show cached balances matched by provider and exact unique key name, preserving history and error behavior | [fix/r3-7466-routing-api-balances](https://github.com/qq01-hub/magpie/tree/fix/r3-7466-routing-api-balances) | `dce118463815c5a5d244fd6955cb6f569277527d` |

## Reproduction and checks

- #8068: browser-only and browser-plus-skills directories both incorrectly detected OpenCode on the old code; both pass after the change, with a real `opencode.json` still detected
- #8068 review: 6 top-level tests and 2 subtests passed, covering Pi, sign-in/library-only directories, shared folders and the agent registration guards
- #7165: old code returned the Azure HTTP 400 or masked SSE error; after the port, Responses and all four Messages client/upstream streaming combinations retry without the rejected sealed item and remember the refusal for the next turn
- #7165: positive and unrelated-error negative cases passed; the same focused selection passed under `-race`
- #7432: old code returned an empty session id or the same opening hash for separate Grok sessions; the port passes separate-session, resume, title, subagent, post-turn-summary and header-precedence checks
- #7432: plugin and remote-gateway propagation passed, including a focused `-race` run; Windows and Linux gateway vet checks passed
- #6456: the old camelCase tool name fails against a local MCP fixture accepting the reported name; the end-to-end search, result parser, endpoint selection and key-only path pass after the fix
- #7385: the reported LobsterAI URL yields no callback port on old code, versus `42961` after the fix; non-loopback, ordinary-query and fragment-port checks pass, as does the simulated plugin's pasted-callback flow
- Combined review after integrating the three production changes: 14 top-level gateway tests, 92 tests and subtests passed, zero failures or skips in 20.402 seconds
- Final five-fix integration at `4728b2a2a82baaa02b562f5e9d09edb4787d9209`: 27 top-level tests, 107 tests and subtests across agent, gateway and provider, zero failures or skips; this adds the four GLM checks and callback/key sign-in paths to the checks above
- Windows `go vet ./...`, Linux `go vet -tags nogui ./...`, Windows GUI-enabled build and Linux `nogui` build passed with the final production changes; all 16 changed Go files are formatted and the complete diff passes `git diff --check`

Machine-readable results: [first five-fix batch](issue-fixes-20261128-r3-batch1-results.json)

The combined selection was:

```text
go test -tags nogui -run '^(TestForeignReasoningWords|TestForeignSealAzureOtherResource|TestForeignCarriedReasoningAzureOtherResource|TestForeignCarriedReasoningAskedAgainWithout|TestForeignSealAcrossGroupMembers|TestForeignSealAzureSummary|TestForeignSealGrokRelayCompactionBlob|TestGrokBuildNamesItsSession|TestPluginToldTheSession|TestRemoteMagpieKeepsTheSession|TestConversationID|TestDshMarksSessionAndCompaction|TestDshMarksOnEveryRoute|TestPluginSessionEdges)$' -count=1 -json -timeout 3m ./internal/gateway
```

The individual commit messages record the reproduction, test commands and limitations
Original patch authors retain their credit: yhzang for #7165, Wyman Wen for #7432, zzy7517 for #6456 and isdoge for #7385; MizuIro-H is credited for #8068's root-cause analysis

## Second batch checks

- #6614: the unchanged provider predicate leaves the selected picker value at `deepseek/pro`, instead of the matching `magpie/deepseek/pro` option; the regression passes with normalization
- #6614: separate temporary configs cover `custom:magpie` and `custom:magpie-anthropic`, main/profile values, entry lookup, model follow, restore, disconnect/reconnect and an unrelated custom provider; four focused top-level tests passed in the independent review
- #6614: a broader selection also exposed the existing Windows `TestHermesProfileModels` fixture sharing the package's temporary `LOCALAPPDATA` instead of its individual test home; it was left out of the focused passing selection and was not changed by this fix
- #7434: the old parser renders the unlimited sentinel as `$100000000.00`; the port retains the original author's change and adds numeric/string cases for finite, zero, negative and exact-sentinel values, including the immediate finite neighbors
- #7434: the balance readers and account management-key path passed, as did the CLI single-card refresh test; no live balance request was made
- Combined at `39181a4fba1602c7f710185e3eed9ac1d20a1cc0`: all seven selected top-level tests and twelve subtests passed across agent and provider, with zero failures or skips
- #5330: old code persists a generic `plugin@user` identity that the provider-specific quota card cannot find; after the original author's patch, the right card receives its timestamp and the same user in two plugins remains separate
- #5330: five provider tests passed under `-race`, plus the tray-follow and menu-bar notification tests; the independent integration review passed all six selected provider/tray tests
- #5330: old generic identities cannot safely be attributed to a particular plugin and are left to expire; the next answer records the correct plugin-specific identity
- #7072: unchanged code asks a plugin returning a structured empty reply 15 times in the fixture; after the fix it asks twice, and an ordered group asks its first member once and last member twice
- #7072: the contributor's substring matcher was shown to mistake unrelated metadata for the error kind and miss JSON whitespace; the supplement parses `error.diagnostics.kind` in JSON and SSE data, including unnamed SSE events, only for busy 5xx statuses
- #7072: the five new tests and their ten subtests passed under `-race`; the independent integration review passed 12 top-level tests and 19 subtests, covering ordinary errors, authentication, existing empty-reply behavior, group failover and patience limits
- #7091: old code cannot discover metadata exposed only at the path-appended AS URL; the contributor's fallback completes discovery, client registration, PKCE authorization and token exchange against a loopback fake
- #7091: a separate regression exposed candidate fields leaking into later responses, producing a false complete metadata record; each candidate now starts empty, and candidate-order and incomplete-response checks pass
- #7091: the MCP OAuth package passed, both new metadata tests passed under `-race`, and cancellation of an in-flight callback was checked for new and existing sign-ins without saving a token
- Credits for this batch: OrionRay / bigbitbox for #6614's analysis, Zigzag / GoodbyeAntwerpBlue for #7434, 李群 / jytx for #5330, 陈新 / CodeNovice2017 for #7072 and sean / xinnyu for #7091
- Final integration at `3a8aa5d88f245416f4c2f2c30e6ff2af7bdef4f3`: 37 top-level tests, 76 tests and subtests across agent, provider, gateway, gui, mcpauth and cli; zero failures and zero skips
- Windows `go vet ./...`, Linux `go vet -tags nogui ./...`, a GUI-enabled Windows build and a Linux `nogui` build passed for the second batch; changed Go files are formatted and `git diff --check` is clean

Machine-readable results: [second five-fix batch](issue-fixes-20261128-r3-batch2-results.json)

## Third batch checks

- #3057: the original `/v1/models` handler response with the drawers header has no `output_modalities`; the port returns exactly `["image"]` and retains the existing discovery fields
- #3057: the HTTP regression and hidden-drawer neighbor passed under `-race`; the independent integration review passed all four selected tests, including model/key and account restrictions for image/video lists
- #3057: the test network guard refused a background models.dev lookup during the restriction tests; assertions used local fixtures and passed without contacting it
- #3057: frankdzh's production patch retains its author; tests and documentation are a separate Q commit
- #5229: three new tests fail against the old code because set/drop, keep-pick and profile fill change or inspect the first duplicate instead of the last effective entry
- #5229: readers and writers now use the same selection, including effort and route migration; entries with `insert`, another plugin's name, or metadata without config are not selected for config writes
- #5229: the independent integration review passed 14 top-level tests and 16 tests/subtests, zero failures or skips, covering duplicate entries, home-layer overrides and restoration of the user's model
- #5229: a broader DSH-only run passed with two platform skips; an accidental whole-agent-package run was stopped and is not counted as verification
- #5229: yetone's root-cause analysis is credited in the production commit
- #4028: the old code rejects the reported LAN host and IPv6 literal and misses IPv6 loopback when checking for the gateway itself; the new tests reproduce each failure
- #4028: review found that the first port check still accepted zero and empty IPv6 ports; separate failing tests now guard those cases, with 1 and 65535 accepted and malformed, out-of-range and unbracketed IPv6 addresses refused
- #4028: a CC Switch config.json fixture is read, offered and imported into the saved provider with its original endpoint and key; imported IPv6 and mapped-IPv6 loopbacks on the gateway's port remain excluded
- #4028: four targeted tests and 15 subtests passed under `-race`; the independent integration review passed 10 top-level tests and 25 tests/subtests with zero failures or skips
- #4028: tests used temporary files only, with no LAN service or real relay access; the earlier broader import selection had one fake-shell platform skip, excluded from the final selection
- #2690: the original code retains Chinese title prefixes and loses localized JSON title fields; tests using the reporter's original input fail before the change
- #2690: review exposed nondeterministic precedence between `title` and `Title`; exact string keys now win, including an empty canonical title, followed by fixed localized order and sorted case-insensitive aliases
- #2690: Chinese, Japanese and Korean JSON/text labels, non-string fields, bare labels and words beginning with a label are covered; the HTTP handler regression verifies a Japanese title returned through the actual Codex title path
- #2690: four focused tests passed under `-race`; the independent integration review passed 10 top-level tests and 12 tests/subtests with zero failures or skips, including title settings, description fallbacks and no-description recording
- #2690: DamienZCollins is credited as the reporter; the original fork was unavailable, so this is an independent implementation
- #6148: nlimpid's original patch is ported with its author preserved; only the optional literal grammar-format wording is added to the refusal matcher
- #6148: the old code returns the reported HTTP 400 for both streamed and complete responses; both pass with the change, including the same-API retry, custom call reconstruction, immediate conversion on the next request, grammar description and unchanged accepting-upstream controls
- #6148: invalid grammar definitions and unrelated errors remain unmatched; three focused top-level tests and four subtests passed
- #6148: the custom-tool selection passed under `-race`, including call IDs, raw custom input preservation and streaming grammar conversion
- Final integration at `494c7478d0eacc5eaa2bd958563f78d86d5857cf`: 41 top-level tests, 64 tests and subtests across agent, provider and gateway; zero failures and zero skips
- Windows `go vet ./...`, Linux `go vet -tags nogui ./...`, a GUI-enabled Windows build and a Linux `nogui` build passed for the third batch; changed Go files are formatted and `git diff --check` is clean

Machine-readable results: [third five-fix batch](issue-fixes-20261128-r3-batch3-results.json)

## Fourth batch checks

- #4312: the old reader returns an empty model and effort and the Web path when Web is an empty template and Desktop has a start model
- #4312: the selected read profile now supplies the model, effort, path, Joined and Check; explicit leads, nonempty or unreadable Web files, shared settings and home patches retain precedence, and writes keep Web-first order
- #4312: 21 top-level tests and 31 tests/subtests passed in the independent integration review, including the prior #5229 duplicate-entry fix, home overrides, restore and sibling-profile diagnostics
- #7564: both host and WSL named-profile target lookups return nil on the old code; the new tests perform real instruction, MCP and skill writes in temporary profile directories
- #7564: six integration tests passed, covering custom PI_CONFIG_DIR, separate base/work/lab profiles, preservation of user instructions, old/current/unknown OMP versions, and a fake WSL probe whose version is independent of the host
- #7564: the extra TestEveryAgentInLibrary guard fails for an unrelated DS Bot target on both the fixed base and this branch; that baseline failure is recorded separately and not counted as a passing check
- #7019: the old relayed Responses path hands Codex limit:8.0 under whole, byte and decimal-boundary stream cuts; normalization at tool_search_call creation returns limit:8 in each case
- #7019: translated Chat controls, fractional numbers, numbers inside query strings, a string-valued limit and raw custom-tool inputs retain their existing behavior; the targeted race run passed
- #7019: non-streaming Responses passthrough remains outside searchTidy and is unchanged by this fix; the local tests do not establish live Codex or MCP service behavior
- #2815: the old CLI reader recognizes the installed version in a fake latest-channel Caskroom but offers no updater; the new end-to-end reader test obtains the latest version and the command brew upgrade --cask claude-code@latest
- #2815: the original TestHowInstalled has its existing Unix-symlink skip on Windows; the added isolated test runs on this host and executes no brew, installer or real client
- #7019 and #2815: their combined integration review passed 15 top-level tests and 25 tests/subtests, including tool-search rendering, IDs, custom input and CLI version parsing
- #7431: the original Qwen target has no MCP path; the port writes HTTP, SSE and command servers to the existing settings file and carries disabled tools in excludeTools
- #7431: tests cover aliases, preserved user settings/comments/servers, same-name adoption, removal, environment references, fake WSL and actual writes after QWEN_HOME changes with the old file unchanged
- Credits: Junfei-Z for #4312, bsbandwl for #7564's source analysis, timonwong for #7019, GinWU for #2815 and Wyman Wen for #7431
- Upstream was inspected again at 1038298ffabb167600a2afe8ddb4a165a2794541; the affected production logic remains present there, and the intervening Claude artifact-rule change is separate from Qwen's MCP format selection
- Final integration at `efa5a1a23b63a67cba53b9a94c03f1eb55271993`: 46 top-level tests and 66 tests/subtests across agent, library and gateway passed, with zero failures and zero skips
- Windows `go vet ./...`, Linux `go vet -tags nogui ./...`, a GUI-enabled Windows build and a Linux `nogui` build passed for the fourth batch; changed Go files are formatted and `git diff --check` is clean

Machine-readable results: [fourth five-fix batch](issue-fixes-20261128-r3-batch4-results.json)

## Fifth batch checks

- #3735: the original parent/fork fixture counts 250 input / 25 output / 30 cache-read tokens on the old code instead of 150 / 15 / 20
- #3735: the author port passes that fixture but still fails full-JSON marker parsing and binary-cache resume; the follow-up handles reordered fields and stores ForkHead in the serialized rare state
- #3735: ordinary subagents, marker words inside normal text, replay/revision, parser invalidation and state schema controls pass; the same parent/fork fixture's AgentCalls returns exactly two calls with the correct totals, through its existing cross-file message-id deduplication
- #3735: 15 selected top-level tests passed under race detection, plus a final race run of the call-detail assertion
- #6696: JSON and SSE requests through two loopback gateway hops reproduce the loss of a client-edited {} argument to a 4,613,947-character cached output; both pass after content matching
- #6696: changed tool names and text force complete history, while unchanged content and recognized metadata omissions retain delta; final_answer omission is accepted but commentary remains distinct
- #6696: long identifiers and many digests fail the old cache size accounting and pass the corrected accounting; scope, expiry and per-route limits pass, and 11 selected top-level tests passed with -race -count=3
- #5221: raw, wrapped and streamed InternLM errors fail classification on the old code; the author's message substring rule also misclassifies unrelated errors, so the final change accepts only the two explicit code/type values
- #5221: real loopback HTTP/SSE handler tests verify zero retries asks one key and records failRefused without resting the account; message-only, quoted and similar codes stay ordinary errors, and focused race tests pass
- #7563: all three new project tests fail on the old code; native skill links, stdio/HTTP/SSE servers and plugin parts are written and removed successfully after the change
- #7563: existing user skills, servers, comments, compatibility files and PI_CONFIG_DIR settings remain intact; the project-native paths follow the checked oh-my-pi source at e045d0a1208f6395f9d5ab85faf9ebc74a7eba4e and do not rely on shared-skill support
- #2835: the old code rejects complete editor SDK caches; the author port falsely accepts another platform and still hides independent SDKs beside Cindy, both reproduced before the follow-up
- #2835: eight selected tests cover complete/partial/wrong-platform caches and Cindy coexistence; Node platform/architecture names are used, and unsupported targets remain absent
- #2835: native Linux/macOS and the newer Claude Linux-musl-specific cache variant were not exercised; the implementation recognizes the exact OS/architecture cache target
- Credits: Silas Su for #3735, Xulin Wu for #6696, Hermes Agent for #5221, bsbandwl for #7563's source references and WenyuRiver for #2835
- The affected production files have no intervening changes between the fixed base and inspected upstream 1038298ffabb167600a2afe8ddb4a165a2794541
- Final integration at `df13223fe1107ea1da68126f17084e2c84ee96ae`: 53 top-level tests and 117 tests/subtests across sessions, gateway, agent and library passed, with zero failures and zero skips
- Windows go vet ./..., Linux go vet -tags nogui ./..., a GUI-enabled Windows build and a Linux nogui build passed; changed Go files are formatted and git diff --check is clean

Machine-readable results: [fifth five-fix batch](issue-fixes-20261128-r3-batch5-results.json)

## Sixth batch checks

- #2609: a copied test helper waits for the parent to move its running executable, then calls the production Executable function; the old implementation returns the obsolete launch path for both short and over-MAX_PATH Unicode destinations
- #2609: the port retains the original author and the supplement uses existing x/sys/windows bindings with a bounded UTF-16 buffer; the independent integration review passed six top-level tests and eight tests/subtests, including invalid handles, the unchanged-path fast path, Scoop junctions and unresolved symlink fallback
- #2609: only temporary test executables were moved; no live Magpie binary, installer or elevated operation was run, and native Linux/macOS execution remains untested
- #6064: both PackyAPI method shapes from egenchen/magpie-packycode at 2a2eeaa fail with gave no key on the old host; the real plugin host now retains the separate key input and saves the expected key and metadata
- #6064: the two integration tests also cover one-time secret entry, secrets excluded from metadata, no-authorize/no-prompts methods and rejection when the key is absent; no real account or browser sign-in was used
- #6710: the old code leaves an identical Git skill unbound and regroups zero skills; local Git repositories now exercise exact copies, older copies, recorded sources, typed locks and real checkout origins
- #6710: review reproduced two additional mistakes in the initial implementation, merging Release/release or Kit/kit and accepting a stale full-URL From record; case-sensitive refs and Git paths remain separate, expired locks cannot claim unrelated skills, and the checkout's actual origin is retained
- #6710: the final independent integration review passed 13 top-level tests and 20 tests/subtests in 175.597 seconds, including existing GitHub and well-known grouping; an earlier worker selection exceeded its three-minute timeout and is not counted as a passing run
- #3604: the old registry has no named LobeHub metadata or embedded icon and does not normalize the mixed-case UA; the author port adds only a request client, with no configuration writer
- #3604: the original SVG fails the existing icon-sharpness guard; the supplement removes two shadow filters while preserving paths and gradients, then verifies the actual embedded asset's HTTP status, MIME and color-icon metadata
- #3604: five selected Go tests passed in independent integration review; headless Chromium and WebKit each passed English and Chinese routing-page checks for the name, icon URL and decoded image, and screenshots were inspected
- #7134: the original registry leaves Kettu under its raw name with a generic icon; the port retains the contributor's captured UA and logo, and adds request-client-only checks plus the actual embedded PNG's HTTP status, MIME and 64-by-64 decoding
- #7134: the first patch exceeds the existing core script budget by nine bytes; the supplement retains both original budgets and removes only separators' spaces in the unchanged PNG icon set
- #7134: six focused Go tests pass; Chromium and WebKit pass in English and Chinese, and removing only the PNG registration reproduces the generic cube in Chromium before restoration passes
- Credits for these changes: 3ZEROS12 for #2609, C0nstFoL for #6064's diagnosis and fixture source, yetone for #6710's diagnosis, Hardy for #3604 and Amigoer for #7134
- Final integration at `1ebc87d614a5253bca64abbbb07e9066008dfccc`: 30 top-level tests and 39 tests/subtests across update, plugin, library, agent and gui passed, with zero failures and zero skips
- The combined routing-client browser test passed all four Chromium/WebKit and English/Chinese cases with both new icons present, and the final WebKit screenshot was inspected
- Windows go vet ./..., Linux go vet -tags nogui ./..., a GUI-enabled Windows build and a Linux nogui build passed; all 82 changed Go files are formatted and git diff --check is clean
- Upstream was checked at 1038298ffabb167600a2afe8ddb4a165a2794541; the only intervening change in these production files adds Orca to the configurable-agent list, separately from the request-client entries

Machine-readable results: [sixth five-fix batch](issue-fixes-20261128-r3-batch6-results.json)

## Seventh batch checks

- #7430: the reporter's two Synthetic records reproduce identical names, missing Infinite reasoning and output, and stale regular-model effort and output metadata on the fixed base
- #7430: only the official Synthetic host interprets its reasoning_parameters, supported_features and max_output_length fields; live effort lists now survive catalog decoration, with missing fields retaining fallback
- #7430: review reproduced fractional and out-of-range output limits overwriting valid legacy data, plus known output being lost in OpenCode when context is unknown; positive integral limits are bounded by the architecture's int range and both OpenCode formats preserve the output
- #7430: the actual Gateway Handler is checked for plain, OpenCode 1 and OpenCode 2 lists using the real registered OpenCode builder; context zero follows the checked OpenCode 1.19.6 default, rather than inventing an Infinite context window
- #7430: 22 top-level tests and 40 tests/subtests passed in independent integration review, with zero failures or skips; the affected catalog, provider and agent checks also passed under race detection
- #6576: MaJingyiFighting's port retains its author and reproduces Desktop aliases leaking upstream, cross-provider advisor loss and missing auto-group stand-ins on the old implementation
- #6576: review adds exact caller-token/path precedence, unrelated-UA controls, subscription-bridge alias preservation and effort/context suffix handling, with real handler regressions for allowed and denied keys
- #6576: another review regression demonstrates that resolving a missing auto group before the original caller is available selects the first relay instead of the caller's own subscription; parsing now retains the identifier until the caller-aware request stage
- #6576: the accepted subscription-priority fixture first verifies the account, caller identity and direct stand-in selection; earlier experiments lacking the subscription's live catalog are not counted as valid red evidence
- #6576: 15 top-level tests and 41 tests/subtests passed in independent integration review, with zero failures or skips; eight focused top-level tests passed with -race -count=3 in 27.040 seconds, including zero advisor calls for disallowed keys and one for allowed keys
- #6377: KiraMio's patch retains its author and makes plugin-generated MCP servers inherit their installed icon only when there is no Library override; cached files use the existing validated icon endpoint
- #6377: review reproduces icon loss after an MCP-only refresh and applies the same enrichment to that response; the actual HTTP endpoint is checked for PNG content and rejection of encoded path traversal and non-image extensions
- #6377: four top-level tests and six tests/subtests passed in independent integration review; the selected GUI checks also passed under race detection, and 32 Chromium/WebKit tests cover five languages, real image loading, explicit overrides, unsafe-file fallback and partial refresh with no remote network access
- #6377: both browser screenshots were saved and the final WebKit screenshot was inspected by the main reviewer
- #6565: WorkBuddy, WorkBuddy AI and CodeBuddy now use the existing incremental line reader; the old code reparses the complete file after an append and counts a complete JSON object before its terminating newline, both reproduced before the fix
- #6565: the last reply ID and model-config stamp survive disk continuation, repeated reply updates mark the old call for replacement, and cloned carry preserves earlier returned calls; truncation, rewriting, ownership changes on append and parser-version upgrades rebuild the shard
- #6565: 18 top-level tests and 34 tests/subtests passed in independent integration review; the final selected new and adjacent tests also passed with race detection at one and four CPUs, including all three version-zero shard rebuilds
- #6565: unnecessary global timezone changes in three existing all-history tests caused a race on the unchanged base; their removal is a separate test-isolation commit, with the original failure and repeated passing checks retained
- #6565: a single measured append to the same real CodeBuddy fixture took 437.82 ms before and 2.01 ms after at 10 MiB, and 6410.53 ms before and 6.87 ms after at 100 MiB; this is a local one-iteration comparison, not a statistical throughput claim or proof of constant cost, since call copying and persistence still depend on history size
- #7221: the reporter's four-group configuration reproduces a missing fully shared Review group and the wrong chosen-member path; nested rule fixtures also reproduce losing Review/Inner ancestors
- #7221: group metadata retains primary and shared positions in source order, and a selected rule carries its full group path while execution candidates remain deduplicated; six real Handler and adjacent tests passed in independent integration review and under repeated race detection
- #7221: browser fixtures use the serialized real Handler traces; visual review then reproduced a third Review model sitting under Task low, fixed by keeping display rows together by their existing paths without changing execution order
- #7221: 44 Chromium/WebKit checks passed across five languages and wide/narrow viewports, including group ownership, unique model rows, fold behavior, multiple routes and the existing group-fold case; main review inspected the wide WebKit shared-group screenshot and narrow Chromium nested-group screenshot
- Credits: zent00 for #7430's original response and diagnosis, MaJingyiFighting for #6576's patch, KiraMio for #6377's patch, yetone for #6565's diagnosis and Riablo for #7221's report and configuration
- All five Go changes together at `b6076ac4b` passed 65 top-level tests and 127 tests/subtests across catalog, provider, agent, gateway, gui and sessions, with zero failures and zero skips
- The final UI follow-up at `2928a1cac` changes no Go source; four combined-head Chromium/WebKit cases passed, followed by successful GUI-enabled Windows and nogui Linux builds
- Windows go vet ./... and Linux go vet -tags nogui ./... passed; all 107 changed Go files are formatted and git diff --check is clean
- The independent UI branch's generated asset archive matched its source tree and served successfully, and its original core-script budget remained unchanged

Machine-readable results: [seventh five-fix batch](issue-fixes-20261128-r3-batch7-results.json)

## Eighth batch checks

- #5308: WindriseAI's two commits retain their original author; Windows/macOS/Linux nogui commands reject autostart before writing an unusable tray entry, while Android's serve-based startup remains allowed
- #5308: actual command and Refresh regressions reproduce the old behavior, and a directory-guard mutation demonstrates that unrelated launch paths would otherwise be rewritten; off/query and system write errors remain intact
- #5308: the real Refresh/Repoint implementation is exercised through in-memory registry seams, retaining arguments and never opening StartupApproved; no actual Run key, startup approval marker or client was read or changed
- #5308: 14 top-level tests and 25 tests/subtests passed in independent review, and the exact selected suite passed with race detection at one and four CPUs; targeted Windows/Linux vet passed
- #5308: native macOS/Android execution and migration of existing Linux/macOS records are outside the change
- #5227: wangjianjq's port retains its author and adapts the eligibility check to the current local, sleeping-WSL and remote-agent structure; agents receiving only the router's HTTP entry no longer need to support the upstream server's variable references or SSE
- #5227: review reproduced a mismatch for WSL's own image server, then aligned UI eligibility with the backend's exact nonremote mcp/image argument check; direct servers and agents without HTTP support keep their restrictions
- #5227: an actual local MCP request verifies the Authorization header is expanded in memory, the agent file contains only the router entry and no secret/reference, and the Library retains its original reference
- #5227: five top-level tests and 15 tests/subtests passed in independent integration review and under race detection; 26 environment-reference and 46 adjacent Chromium/WebKit browser checks passed, followed by 12 stable screenshot checks, with the final WebKit Chinese editor inspected by the main reviewer
- #5227: the additional TestRemoteAgentGivenTheRoutersServers case fails with dsh is still an agent here on both the candidate and an independent clean base on Windows; it is recorded as an existing environment-dependent failure and is not represented as passing
- #7069: the old implementation restores Codex on all four successful replacement paths: plain restart, manual update, automatic update and handover fallback; the fix marks the process only after a replacement is arranged successfully
- #7069: failed restart attempts still permit restoration on a later real quit, explicit Disconnect remains effective and successful handover retains its existing shutdown behavior; only process launch and agent-restore boundaries are replaced in the tests
- #7069: seven top-level tests and 15 tests/subtests passed in independent integration review; the safe exact selection passed repeated checks and race detection, and Linux nogui vet passed
- #7069: an inherited broader check attempted to execute an invalid temporary binary and was refused by Windows; it is excluded from the confirmed reruns, which do not start real desktop programs or change live configuration
- #7547: six HTTP failure fixtures reproduce the missing Usage Requests and Recent calls rows for compact and memories endpoints; connection failures and an API-key 401 missing its vendor message were reproduced separately
- #7547: failure-only recording retains the endpoint, request ID, error type, native session, provider account, gateway key and network bytes without opening a live route; regular responses keep their existing single-record path and successful non-turn calls stay outside the chat ledger
- #7547: 11 top-level tests and 17 tests/subtests passed in independent review, followed by the worker's race and scoped Windows/Linux vet checks; HTTP 200 bodies cut partway through remain outside this change
- #6420: Ouyang Xingyuan's original commit and co-author attribution are retained; the time suffix reads Unix seconds/milliseconds, numeric strings and date text without inventing a routing allowance
- #6420: the original case fails on the base, and independent boundary cases fail on the author patch for a date in another timezone and a float outside int64 range; both now pass without changing global time.Local or relying on a fixed current year
- #6420: seven top-level tests and 13 tests/subtests passed in independent review; the six exact provider cases passed race detection three times, and the original core-script budget is unchanged
- #6420: 30 final browser/localization checks passed across Chromium/WebKit, five languages and 420/1100-pixel viewports; actual hover text, bounds, Check balance and Save were checked, and Japanese/German example labels were corrected after review
- All five changes together at `4e22f6933` passed 44 top-level tests and 85 tests/subtests across six packages, with zero failures and zero skips
- The final follow-up at `952dcc6ca` only updates Japanese/German text and browser assertions; its Go sources equal the passing combined regression head
- Windows go vet ./... and Linux go vet -tags nogui ./... passed
- The final integration head passed 16 selected browser cases across both changed UI areas, followed by GUI-enabled Windows and nogui Linux builds; 129 changed Go files are formatted and git diff --check is clean

Machine-readable results: [eighth five-fix batch](issue-fixes-20261128-r3-batch8-results.json)

## Ninth batch checks

- #6725: the final regression fixtures fail on the original production code for four dotted/window identifiers and two Mythos pricing paths; the five-line fallback combines window removal with the existing exact, dotted/dashed and canonical lookup
- #6725: 14 top-level tests and 19 tests/subtests passed in independent review; the same neighboring selection passed 20 runs under race detection, and scoped Windows/Linux vet and builds passed
- #6725: distinct full-window prices, provider order, canonical IDs, known unpriced variants, invalid window marks and unknown versions retain their existing behavior
- #7317: Ambrose's original author is retained; the original trace replay fails with first text 19484 instead of the preamble's 2726, while resumed output now has its own field
- #7317: review found and reproduced a missing observer field and uncounted sparse-map memory; the follow-up fixes both, and private disk caches continue to invalidate through their existing source signatures
- #7317: 20 top-level tests and 68 tests/subtests passed in independent review; actual Handler fixtures cover a provider, Codex's own backend and retry timing across Recent, Trace, Try, Usage and the ordinary observer, with repeated race checks passing
- #7317: cold-disk reconstruction, settled cache keys, old records without the new field and compressed/unpacked/clipped memory counts pass; 20 final Chromium/WebKit checks across five languages and two widths plus four adjacent burst-speed checks pass
- #7539: StringKE's original patch and author are retained; ten Chromium language/width cases fail on the base because the trial figure never appears, while 44 fold and neighboring cases pass after the port across both engines, five languages and two widths
- #7539: quota calculations, routing, the tooltip, mixed-plan behavior and Hide plans remain unchanged; the original script budget passes, and the reviewer inspected the narrow Chinese screenshot
- #7317/#7539: the combined routing assets passed 42 browser tests/subtests, with no failures, skips or cancellations
- #4651: the base discovers only the default Codex history; the fix reads Cindy and CindyGlobal homes, including archive-only histories, while keeping native parsing and session keys intact and assigning returned usage to Cindy
- #4651: review reproduced permission leaks and omissions, retained-object reads, an unauthorized default-home title and missing Cindy native IDs; ownership now controls listing, direct reads and title-index access, with explicit Codex-only, Cindy-only, both and neither controls
- #4651: 22 top-level tests and 28 tests/subtests passed independent review, with two race runs and scoped Windows/Linux vet/build checks passing; derived usage snapshots are invalidated and cached call objects are not mutated
- #4651: per-pass ownership resolution cuts the 512-path allocation check from 8448 to 1024, with allowed/appsOf at 1068; Windows casing and a junction retargeted between passes remain recognized, without a global stale ownership cache
- #4651 integration preserves the already-reviewed WorkBuddy parser versions while raising Cindy's version, and keeps both subsystem documentation additions
- #6674: Xulin Wu's original patch and author are retained; all 20 base cases fail because thirteen rings squeeze the account and reset lines to zero width and overflow their card
- #6674: the final fix and neighboring dial/card checks pass 34 browser cases across Chromium/WebKit, five languages and 440/360px widths; six rings move below the name while five retain their compact row
- #6674: local reuse of the existing element helper saves 54 code bytes in the same card function, keeping the original core budget without adding a new CSS compatibility requirement
- #6674: an 80-case neighboring run has 75 passes and five failures; four quota-family failures also occur on the clean base and match #7806, while the long-line WebKit click timeout passes its focused rerun, so that broader run is not reported as fully passing
- Combined production head `949a02168`: 59 top-level Go tests, 124 tests/subtests across seven packages passed with zero failures or skips, including WorkBuddy/Cindy parser-version and incremental-cache checks
- The combined panel run passed 32 of 34 cases, with two WebKit 360px tab-click timeouts; both exact cases passed a focused rerun after builds and vet completed, without a code or timeout change
- Windows and Linux vet, the Windows GUI-enabled build and Linux nogui build passed; 160 changed Go files are formatted and `git diff --check` is clean
- A mechanical UI scan found 14 existing patterns outside the changed quota-card rules; its empty-image finding is an existing source comment, not a rendered image

Machine-readable results: [ninth five-fix batch](issue-fixes-20261128-r3-batch9-results.json)

## Tenth batch checks

- #7129: actual Front HTTP and WebSocket fixtures reproduce the missing tag on the original code; the fix reads the same identity/version's cached backend tag, combines it with Magpie's current catalog tag and performs no extra model-list fetch
- #7129: review separately reproduced lost OAuth cache identity behind a managed gateway key, extra metadata events sent to an embedded client and a configured vendor reply header overriding the catalog tag; all three have dedicated failing-before/passing-after evidence
- #7129: 11 top-level tests and 46 tests/subtests passed independent review with zero failures/skips, and the final selection passed three race runs plus scoped Windows/Linux vet
- #7129: cold cache, missing/different version, other accounts/tokens, renewed tokens and gateway-key-only requests are covered; generic Responses retains vendor headers and client detection while the Codex backend path reserves its own catalog tag
- #6935: ten language/width cases on the base reproduce `nihao你好` with the original input disconnected during Chromium CDP composition; the fix keeps the existing input, toolbar and body connected, including during ranking and background rereads
- #6935: review limited detached rendering to an existing Memory input, keeping first render and other tabs on their previous path; current focus/selection is left alone, while replaced editors still receive their usual restoration
- #6935: independent combined-head review passed 50 tests/subtests with zero failures/skips across the IME, Memory selection and Instructions suites; worker Skills checks also passed both engines, and the reviewer inspected the narrow Chinese screenshot
- #6935: stale rankings after tab changes, unfocused search, caret editing, Chinese insertion, clearing and empty results are covered; WebKit uses simulated composition events, not an OS IME, and real WebView2 was not tested
- #6935: neighboring Memory line-height and Library reopen tests fail on both candidate and base and correspond to already-answered #7735 and #6751; neither is included in this fix or reported as passing
- #5592: Xzaohui's author is retained; all 20 base browser cases fail on missing fourth/fifth shared windows and all pass after removing the caller's three-window cap, with three-account means, account-only exclusion and fold/unfold checks
- #5592: combined-head review passed 40 aggregate/ring checks with zero failures/skips; worker aggregation neighbors passed 33 checks, and the original script budget passed
- #5592: four neighboring quota-curve test failures point to an obsolete DOM traversal, also reproduced on the base and already filed as #6789; that broader run is not reported as passing
- #6854: the original author is retained, with native Windows fake-command coverage for identity collisions and plugin-list reads; review also reproduced persistent false-negative caching after a transient failure
- #6854: each path now retains only its most recent file stamp/result, execution errors are not cached, and unchanged successful probes remain cached; changed files, equal-size timestamp changes and recovery without modifying the executable are tested
- #6854: 11 independent tests passed without failures/skips, as did five race runs and Windows/Linux vet; final failing-before/passing-after runs inject both discovery functions to enumerate only the temporary PATH
- #6854: earlier discovery runs read the real Windows registry through proc's path stamping and are excluded from final evidence; final runs use isolated discovery and fake commands, with no registry writes or installed client execution, and Unix/Bun discovery runtime tests were not run
- #4677: the original browser fixture masks Google inside Google AI Pro and masks a chosen name that matches another account; the fix separates label-only card titles from account and seat tooltips
- #4677: review reproduced cached-reading diagnostics disappearing on count and unlimited cards that return before the timestamp line; the follow-up preserves the complete masked diagnostic in the account tooltip before those returns, without changing the layout
- #4677: original-error and cached-error details, account/name collisions, distinct seats and repeated hide/show toggles are covered; both independent final browser matrices passed 20 cases across Chromium/WebKit, five languages and 1100/420px widths, and the original script budget is unchanged
- Combined production head `98f3852e7b445b3590c8c9bb1d5a439ff527db76`: 23 top-level Go tests and 58 tests/subtests across gateway, library and gui passed, with zero failures or skips
- Combined UI review passed 50 Memory/selection/Instructions checks and 40 aggregate/ring checks; final masking review passed 19 of 20 cases with one WebKit 1100px account-expansion click timeout, and that exact case passed a focused rerun without changing code or timeouts
- Windows and Linux vet passed before the final JavaScript-only diagnostic follow-up; both final GUI-enabled Windows and nogui Linux builds passed, all 168 changed Go files are formatted and `git diff --check` is clean

Machine-readable results: [tenth five-fix batch](issue-fixes-20261128-r3-batch10-results.json)

## Eleventh batch checks

- #6537: the reporter's repeated calls and results with fixed system notes fail to trigger the original guard; the fix hashes the complete note text and role with each exchange, preserves the original Parts storage and keeps the existing eighth-turn nudge/ninth-turn stop
- #6537: review reproduced unknown raw instruction blocks being dropped by the parser and then mistaken for unchanged notes; Anthropic and Chat now conservatively bypass this guard for unrecognized note shapes before parsing, without changing the common parser or other protocols
- #6537: independent review passed 16 top-level tests and 113 tests/subtests with zero failures/skips, including actual Front stream/whole requests, changed results/arguments/notes/roles, waits, user follow-up, optout and nudge preservation; repeated race checks and scoped Windows/Linux vet passed
- #6537: removing the Parts clone fails the mutation sentinel; unknown-only and text-plus-unknown instructions fail on the initial implementation, and both Anthropic and Chat regressions pass after the follow-up
- #8060: a real headless Chromium service worker and loopback server reproduce document/preload, iframe/preload and a second iframe request on the original code; after the fix, viewer reload and live iframe refresh each consume the iframe preload once
- #8060: independent review passed all 20 artifact-install browser checks and TestAppWorkerJS; iframe failure does not get the window's offline replacement, the top-level offline page still works and a worker without navigation preload leaves network navigation alone
- #6544: the original synthetic long/short cycles fail to stop across seven event shapes and four protocols; the fix keeps a bounded 256-entry hash/word ring and compares complete case-sensitive units for periods 1-64, requiring at least max(128, 4*period) units and at least half with words
- #6544: independent review passed 15 top-level tests and 62 tests/subtests with zero failures/skips, and the same selected suite passed race detection; cancellation, single retry, optout, three-copy negatives, numeric/code changes and suffixes beyond the old shortened key are covered
- #6544: replacing the full-unit hash with the old shortened key makes three progress controls fail; scoped Windows/Linux vet passed, and fixed-iteration local scanning benchmarks measured 53-58% more CPU, about 0.94ms extra for 4096 units, with no additional per-unit allocation, not a whole-gateway throughput result
- #4549: both engines and all five languages fail the original 1180px name alignment, with name starts at 421.76/457.76/473.76; the fix gives member logos a common 68px slot only when a list contains a multi-provider subgroup
- #4549: independent review passed 50 browser tests/subtests across alignment, row dragging and member information, with ordinary/single-provider lists retaining compact spacing, narrow rows wrapping and no child overflow or row overlap; the original script budget passed and the reviewer inspected wide Chromium and narrow WebKit screenshots
- #7946: the original account card has no own-count line; the fix reuses quotaText for each visible counted window, follows used/remaining mode and leaves percentage-only and error cards unchanged
- #7946: all 24 account-allowance browser checks pass independently and after integration, including multiple accounts/windows, decimal amounts, five languages, light/dark themes and 360px fit; the reviewer inspected the German narrow-panel screenshot
- #7946 integration preserves #6674's more-than-five-rings wrap and existing dial helper, adds only reset-Date reuse from the independent branch and retains #4677's complete cached-reading tooltip
- Combined production head `ae4b7572f`: 33 top-level Go tests and 177 tests/subtests across gateway, artifact and gui passed with zero failures/skips
- Combined panel browser review passed 63 of 64 cases; the remaining WebKit Japanese 360px case timed out clicking the Usage tab and passed an exact focused rerun with no code or timeout changes
- Windows and Linux vet, the GUI-enabled Windows build and nogui Linux build passed; all 174 changed Go files are formatted and `git diff --check` is clean
- Credits: alympra for #6537/#6544, so2liu for #8060, yetone for #4549 and SkyeBeFreeman for #7946

Machine-readable results: [eleventh five-fix batch](issue-fixes-20261128-r3-batch11-results.json)

## Twelfth batch checks

- #6443: both fresh and completed-history interruption fixtures fail on the original code with previous_response_not_found; the fix retains prior and fresh input under the explicitly accepted response ID before acknowledging its cancellation
- #6443: independent review passed nine top-level tests and 11 tests/subtests with zero failures/skips, covering actual Front WebSocket traffic, upstream cancellation, wrong IDs, cross-socket isolation, discarded partial output and another normal continuation afterward
- #6443: keeping output items instead of nil causes both extended regressions to fail with one extra input item; after restoring the exact source, three race runs and scoped Windows/Linux vet passed
- #6443: the initial extended fixture omitted a commentary phase and was held by the existing phase-tidying code; that timeout was a fixture error, corrected before the passing runs, and this change does not address the separate terminal-event/interrupt race
- Credit: MiracleCrane for #6443's reproduction and proposed fix
- #3987: the original UI loses the affected instructions file's only failure indicator when its summary is hidden; the fix adds a localized accessible mark with the complete diagnostic and a separate agent/path row for whole-file MCP failures
- #3987: independent combined-head review passed 58 browser tests/subtests with zero failures/skips across Chromium/WebKit, five languages and wide/narrow viewports, including hidden-summary behavior, no-server pages, item-level exclusion, no writes from reading/hiding and a chip write clearing then restoring the marker
- #3987: the original core-script budget passed; the reviewer inspected the narrow WebKit screenshot, and asleep-agent paths remain inert while the gateway page retains remote-only visibility
- #3987: neighboring summary-card WebKit geometry tests measure a close control as 0px instead of 44px in several languages; the same error class recurs in an unchanged base archive, with varying languages, and that broader run is not reported as passing or modified here
- Credit: yinwu01 for #3987's report
- #7712: vashone's author is retained while adapting dialog matching to the current shared dialog helper; cold-resume and summary-offer prompts receive Esc, preserving the conversation and user preferences, and prompt text quoted in history is ignored
- #7712: the original classifier turns quoted local TUI failures into 429/quota/credit outcomes or retries a local 400; a dedicated pure-function regression reproduces these failures and retains actual upstream quota handling and explicit status precedence
- #7712: independent review passed six exact top-level tests and 23 tests/subtests with zero failures/skips, using Windows fake PTYs that execute only the test binary; the same selected worker checks passed race detection and Windows/Linux scoped vet
- #7712: disabling only resume dismissal leaves the fake client unanswered for 30 seconds and fails the new regression; the mutation was restored before final checks, which also cover deaf dialogs and caller deadlines
- #7712: an earlier reviewer selection included an author Unix shell-harness subtest, which skipped on Windows before running the harness; that review was stopped and excluded, and the final exact selection uses the portable fake PTY and pure-function checks only

- #6639: the captured Codex 0.169 request loses five multi-agent tools on the original Responses path; the fix restores tools found in Lite history only when the reshaped request still offers current tools, preserving non-tool input bytes and ordinary translated loading positions
- #6639: review identified existing current definitions that remained deferred; root, MCP namespace and opened functions-namespace callability regressions all fail before the supplement, then pass while retaining the current schema and unmatched deferred siblings
- #6639: independent review passed 19 exact top-level tests and 29 tests/subtests, zero failures/skips; the same worker selection passed race detection and scoped Windows/Linux vet
- #6639: removing the nonempty-current-tools guard fails the compaction boundary; the mutation was restored before final validation, and no real Codex or upstream provider was used
- Credit: yetone's captured request and @m0eaki's spawn_agent report for #6639

- #7819: actual temporary credential files reproduce missing key-type metadata, and the original browser editor has no Keys field; the fix classifies only nonempty all-API accounts as keys, preserving OAuth, mixed, unknown and empty account naming
- #7819: independent review passed four exact top-level Go tests and nine tests/subtests, zero failures/skips, checking model-listed B/C before A and unchanged A/B/C fallback for a model nobody lists
- #7819: the worker's four-file browser run passed 66 tests/subtests; after replacing the new test's opening path with actual provider-row and close-button clicks, its final two-engine/five-language/two-width run passed 22 tests/subtests, with a narrow Chinese WebKit screenshot inspected
- #7819: two neighboring account-editor tests use independent pages per scenario after their original repeated navigation reproduced cancelled-fetch page errors against unchanged assets; their assertions remain intact, and this fixture-only commit does not count as another issue
- #7819 integration: the older integration base lacked the newer switch-only note carried by the patch context; the reviewed note and its four translations are retained without importing unrelated upstream account-switching code
- Credit: zwenooo for #7819's report and credential-kind distinction

### Twelfth five-fix integration

- The combined selection ran 38 exact top-level Go tests and 72 tests/subtests across gateway, claudetui, gui and provider: 71 passed, zero skipped, with only the core-script budget failing at 1,283,089 bytes against its unchanged 1,282,778-byte limit
- Identical confirmation-dialog setup and proxy-field visibility code were shared without changing labels, focus, callbacks or mode conditions, saving 428 code bytes; the final independent budget check passed at 1,282,661 bytes, leaving 117 bytes of room
- Review caught a helper name colliding with the existing proxy URL parser before release; it was renamed to `proxyFieldMode`, with both helpers present under distinct names and actual proxy-mode/save interactions passing afterward
- The initial combined browser run passed 50 tests/subtests covering #3987, #7819 and translation keys; the final helper change additionally passed 22 existing disconnect/forgotten-account cases, four Codex cancel/Escape/sign-out cases and four provider/account/key proxy-mode cases across Chromium and WebKit
- The final production head `42e7506786bdfed900cee8e3c859796b843c7195` also passed all 22 plugin account-editor cases again after the helper change, and both platform vet/build pairs were rerun successfully against it
- The proxy fixture's first attempt lacked the saved-proxy preference because it had not visited Settings; the corrected fixture waits for Settings → Network through normal UI navigation before opening Providers, and does not set application globals or call the helper directly
- Windows/Linux repository vet, Windows GUI-enabled and Linux nogui builds passed; all 185 changed Go files were formatted and `git diff --check` passed
- Machine-readable results: [twelfth five-fix batch](issue-fixes-20261128-r3-batch12-results.json)

### Thirteenth five-fix integration

- #7551: old code omits shared instructions from existing/missing Hermes identity files, profiles and fake WSL homes; independent review passed eight top-level tests and 12 tests/subtests, covering preserved identity, no import of personal identity, idempotence, removal and home isolation
- #7551: Hermes source at `4957e8e4e95502c23a92d3731efb603b91b2b473` confirms the SOUL.md consumer; Hermes deliberately skips it for delegated agents, so this change covers its main agent only, without claiming native Hermes execution
- #6731: a local consumer reproduces the reported pure-reasoning 4096-token failure through real Dream → distillComplete → gateway routing; all three supplied capability sets then complete an archive and advance Dreamt, leaving the user's stored effort unset
- #6731: independent review passed nine top-level tests and 12 tests/subtests; scoped race/vet passed, explicit picks and unknown-level behavior stay unchanged, and the shared artifact reasoning policy was not altered
- #6731 limitation: the test supplies model reasoning levels through SaveLive, and no current WorkBuddy model response was captured; the plugin Variants / borrowed-efforts path can supply levels, but an actual account yielding none retains its prior behavior, so the reporter's live WorkBuddy case is not claimed as verified
- #7494: original generated URLs remain fixed across versions and fail the reproduction; the adapted author patch passes five reviewer tests covering changing versions, special characters staying within one query value, the real handler's no-store behavior and unchanged static hashes/ETags
- #7494 limitation: the server URL/handler behavior was verified locally, but stale browser memory-cache reloads and a real service update were not exercised
- #7635: the author's out-of-order reproduction and four cancelled-editor automatic/upload success/error boundaries fail against old resources; the worker's final issue file passed 30 cases and two neighboring files passed 40 cases
- #7635: the old narrow WebKit Japanese scroller also clamps from 346 to 292 against untouched base assets when the temporary Looking label wraps less; initial scrolling is centered while the exact scroll-position equality assertion remains intact
- #7485: three held-sync-lock paths fail after five seconds on the original code; independent review passed four top-level tests and seven tests/subtests, covering actual gateway status, router calls/descriptions, atomic saved revisions, invalid configuration, local command repair, unchanged direct commands and immediate off
- #7485: the same selection passed race, Windows/Linux vet passed; a broader neighboring stdio test fails equally on base because its fixture HOME falls outside its test sandbox (#5290, already replied to), and neither that guard nor unrelated code was changed
- Credit: babyjiang7 (#7551), shikihane (#6731), retained author MRQC-st (#7494), retained author wlndysky (#7635), and wlz6's report/inline patch (#7485)
- Combined production head `76843ba7f`: 27 exact top-level tests and 37 tests/subtests across library, gui and memdistill passed with zero failures/skips; Windows/Linux repository vet, Windows GUI and Linux nogui builds passed, 193 changed Go files were formatted and `git diff --check` passed
- The integrated 70-case icon browser run passed 67 cases and had three WebKit provider-row click timeouts before reaching an icon operation; all three exact cases passed when rerun with the same code, assertions and timeout, recorded separately rather than rewriting the original result as fully passing
- Machine-readable results: [thirteenth five-fix batch](issue-fixes-20261128-r3-batch13-results.json)

### Fourteenth five-fix integration

- #7471: old production code gives third-party models generic instructions even when matching official live entries are available; the retained author patch was scoped to instruction fields, trusted sources and existing cache priority, without changing embedded prompts or window resources
- #7471: independent review passed 15 top-level tests and 24 tests/subtests, including raw entry ordering, duplicate slugs, template-only entries, relay/lookalike source exclusion, remote original entries and unknown-model fallback; provider race passed
- #2805: the author's old-code browser reproduction misses both account names; review then reproduced an own-label masking regression and reused the existing panel account-name behavior, preserving the earlier #4677 masking fix during integration
- #2805: integrated browser review passed 14 issue cases and 24 alias/part neighbors, Chromium/WebKit and the files' five-language cases; the unchanged core script budget passed, and the isolated branch retains the original author plus the review commit
- #5377: the real Copilot provider, token signature, model parsing and TestModels path hit local endpoints; old code sends image-capable models to chat, and the first repair's 404/405 fallback was separately reproduced before preventing the extra chat request
- #5377: six top-level reviewer tests and nine tests/subtests passed, with the same worker race selection covering image request parameters, normal chat, 400/404/405 failures, ChatGPT, OpenRouter and ordinary API keys; a real Copilot account was not used
- #7681: middleware-only option edits preserve the provider host and cache, while mixed Bun entries, installation files, path source, spec/off/config/prefer and provider options retain invalidation
- #7681: two review findings were reproduced and fixed before publication: a first-check concurrent write paired an old stamp with new input, and a local middleware save acknowledged unrelated unobserved host inputs; saveUnseen now leaves the old observation baseline intact for checkList
- #7681: independent review passed 14 top-level tests and 20 tests/subtests, including seven new external/during-save scenarios; race and six deliberate mutations passed their expected checks, with final-source restoration verified by hash; a separate source reviewer cleared the save-observation blocker and checked lock ordering and background observer interleavings
- #7681 limitation: tests use isolated files and in-memory host fixtures, without a real Bun long-running request; the ten-minute retirement policy and paid-call retry policy were not changed
- #7466: the reporter's inline patch displays already-read API balances alongside Routing tallies; review reproduced the case-folded key identity error and kept exact unique names within the provider, including literal punctuation and sole unnamed-card fallback
- #7466: integrated review passed 14 browser cases and the worker's final refresh/wallet neighbors passed 56, covering zero/stale amounts, part/read errors, manual refresh, history exclusion, both engines and five languages; the 420px WebKit screenshot was inspected with no horizontal overflow
- #7466 execution record: the original neighboring run ended without a summary after both account-window parent cases completed, so it is not recorded as a full pass; a replacement browser run accidentally inherited default C-drive TEMP and was superseded by a completed D-drive TEMP/TMP run, while Go caches remained on D
- Credit: retained author okbexx (#7471), retained author Randy and broven (#2805), yetone's root-cause report (#5377), retained author LiuWei (#7681), and WangHunter's inline patch (#7466)
- Combined production head `c6b12783cc1d84bce5961435e4702b6782063efb`: 47 exact top-level tests and 100 tests/subtests across provider, codexcat, plugin, gateway and gui passed with zero failures/skips, including the earlier #7129 catalog-tag neighbors and unchanged core script budget
- Windows/Linux repository vet, Windows GUI and Linux nogui builds passed; 203 changed Go files were formatted, and the final whitespace check removed one redundant EOF blank line from an earlier browser test without altering behavior
- Machine-readable results: [fourteenth five-fix batch](issue-fixes-20261128-r3-batch14-results.json)

## Environment and limits

Windows 11 amd64, Go 1.26.8 and Bun 1.4.5
The Go SDK, `GOCACHE`, `GOMODCACHE`, `GOPATH`, `GOTMPDIR`, `TEMP` and `TMP` are on D:
Tests use temporary homes, local fixtures and loopback servers
No real client, installer, elevated action or live gateway restart was used
Real Azure/Grok accounts and Linux/macOS runtime behavior were not tested
No full repository suite was run in this round, to avoid tests that launch desktop applications or restart services
This report describes completed checks only and does not claim a fully passing repository suite

#8010 and #8071 were not reproduced on the fixed base and are not counted as fixes
#8070 remains deferred while the T3 Code title source needs a representative local database fixture
