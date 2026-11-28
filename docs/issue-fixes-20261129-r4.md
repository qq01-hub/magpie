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

## Environment and limits

Windows 11 amd64, Go 1.26.8, with the Go SDK, build cache, module cache and temporary directories on D:
Tests use temporary homes, local fixtures, fake executables or loopback servers
Only exact reviewed test selections run, avoiding tests that launch real desktop applications, installers or services
Each batch records its actual red/green tests, relevant boundary and race checks, builds and unverified behavior
No full repository suite or real vendor/client coverage is implied by a passing selected regression run
Linux vet/build checks are cross-platform compilation checks, not Linux runtime tests
