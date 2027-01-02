# Changelog

## [1.12.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.11.0...v1.12.0) (2027-01-02)


### Features

* **checkpoint:** classify a freeze round's fixes as wording or behaviour ([1b1ba70](https://github.com/nicolaspearson/claude-ephant/commit/1b1ba706638ac858b1c9b94b9e1b989bf807541c))
* **plan:** write status lines with ele plan tick, progress, inbox and block ([14549f5](https://github.com/nicolaspearson/claude-ephant/commit/14549f52f22734417185e061f477fad35786f51e))
* **run:** make tied plans due an alignment pass only at a waited-on tick, a batch's last tick or the run's end ([addf269](https://github.com/nicolaspearson/claude-ephant/commit/addf26965f20bcbe9c120cb88b6ce4a847cbb5bd))
* **run:** print each wait line's message and next command, list standing lines under status Open:, and refuse a refused commit's question under auto-pilot ([068cfa7](https://github.com/nicolaspearson/claude-ephant/commit/068cfa71f4362afd77a927df0535ac395e9298c7))
* **skills:** write plan status lines through ele plan inbox, progress and block ([a0cf468](https://github.com/nicolaspearson/claude-ephant/commit/a0cf4687d895f7cb9f1b8f5550eb289e2cbe502e))
* **write-report:** fold pr in as a pull request format and remove /ele:pr ([bac5b8d](https://github.com/nicolaspearson/claude-ephant/commit/bac5b8d07a931cdc98ca5c648bb1de0c7a907fdc))


### Bug Fixes

* **write-report:** keep the skill typed-only for pull request bodies ([041beb1](https://github.com/nicolaspearson/claude-ephant/commit/041beb1dcd2933ee67afcf59fe9eb53452e27b0f))

## [1.11.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.10.0...v1.11.0) (2026-12-28)


### Features

* **audit:** plan-audit and ticket-audit ask through the question tool and raise no notes ask; rex-mode logs rex-ask-audits progress ([ed49bbc](https://github.com/nicolaspearson/claude-ephant/commit/ed49bbc89ecbeb38d9868d675ccb4c3006c5b22c))
* **checkpoint:** ele checkpoint stats --classes counts the mechanical classes, --project keeps one project, and log writes each gate finding's kind ([524c949](https://github.com/nicolaspearson/claude-ephant/commit/524c949fdf1feed41ea2bd1dfe785970e1a25d99))
* **checkpoint:** the gate clears done words that claim nothing, and reads git -C commits and one-word reports ([b5042a7](https://github.com/nicolaspearson/claude-ephant/commit/b5042a7462d6cd30e3688e32d6e5d5b96a04af3a))
* **checkpoint:** the gate records each line it cleared in a reply with no claim, and ele checkpoint cleared lists them ([e093e34](https://github.com/nicolaspearson/claude-ephant/commit/e093e34dcba7351bd45c101fd81d61eaaedc7112))
* **checkpoint:** the gate's block names the line it read as a done claim, recorded on hook-block as claimLine ([357a5dd](https://github.com/nicolaspearson/claude-ephant/commit/357a5dd86f5f1efd66e36cbe17af7b791cf0a548))
* **forget:** a forget that brings back a plan candidate says a finished one closes with a Done: decision; plan-audit and remember name the Done: form; dated-candidates candidate-close ([01ad21b](https://github.com/nicolaspearson/claude-ephant/commit/01ad21b9a7e91110c49d0b26b991ab8186178017))
* **plan-audit:** drafts mode takes the loop's settled findings, passed by the Audit step from pass 2 and convert's re-audit ([a2a2e7b](https://github.com/nicolaspearson/claude-ephant/commit/a2a2e7b08255a1e575deba7f7c232b0aeaaf5bf0))
* **plan:** ele plan audit-gate refuses a review loop's plan reviewers when the previous pass ran no plan-audit drafts call with settled; plan-review-asks logs audit-each-pass progress and adds draft-code-read ([c01d286](https://github.com/nicolaspearson/claude-ephant/commit/c01d286b221002bbfd3d58886a0c0b3c561106cb))
* **plan:** the review loop asks open blockers and majors after passes 1 and 2, the latest settled line wins, and a deferred finding holds no pass ([d56d7fb](https://github.com/nicolaspearson/claude-ephant/commit/d56d7fb9a5043e002ea835e5166f123df942df24))
* **plan:** the review loop's rounds show each draft's diff as its hunks with unchanged lines cut, then the diff's path ([7ff2851](https://github.com/nicolaspearson/claude-ephant/commit/7ff28516d8e754ff38d97968dbd522f33ac70acb))
* **run:** ele run close closes a tab gone on past its short commit and stopped beside its own launch; the coordinator offers it; super-agent ticks close-gone-on ([b8af02b](https://github.com/nicolaspearson/claude-ephant/commit/b8af02b3329802000bfe70b55e8d1e33ed7305c6))
* **run:** ele run status --tab shows a tab's ele run left ruling; run status help names it; super-agent ticks tab-left ([76b0295](https://github.com/nicolaspearson/claude-ephant/commit/76b02955b2b43a8e8571d978bf16c6c900295b0f))
* **run:** ele run status shows a tab's ele run left ruling; super-agent ticks status-left ([ce914f2](https://github.com/nicolaspearson/claude-ephant/commit/ce914f2ee264973df1976b6d0362f23a17578dda))
* **run:** ele spec check --run refuses a plan's open item under no group, a one-item group with no test steps owes no pass, and the plan and spec skills write walk groups; super-agent ticks batched-walks ([ff04c05](https://github.com/nicolaspearson/claude-ephant/commit/ff04c05da7f8dc1b83f4ea37c6feee5abe3196be))
* **run:** under auto-pilot a tab commits work short of done or after its tick with no yes ([697d977](https://github.com/nicolaspearson/claude-ephant/commit/697d977a0bfa09687458dc54837a76ec31f97587))
* **self-audit:** the skill gives every gate block the cause of the line it fired on, bounds its window by an end day, and reads replies and cleared lines ([4d94bc6](https://github.com/nicolaspearson/claude-ephant/commit/4d94bc610c06a4010053a29b7c5f485150893db3))
* **sessionstart:** the owner's candidate review nudge carries due plan candidate counts per project, shows first and with reminders off; dated-candidates review-nudge ([a4cdb86](https://github.com/nicolaspearson/claude-ephant/commit/a4cdb86676b71696748b9f487a1e1a6e800cc534))


### Bug Fixes

* **checkpoint:** ele checkpoint stats --project counts only that project's temp-directory runs, and the unreadable line says it covers the whole log ([4982b52](https://github.com/nicolaspearson/claude-ephant/commit/4982b5208bcf77961aefdde24495800760dfdb51))
* **plan-audit:** triage names the other three dispositions for Other; rex-mode ticks rex-ask-audits ([961f47f](https://github.com/nicolaspearson/claude-ephant/commit/961f47f943ef9bd6c66bf91d4707d90be3b51efe))
* **run:** keep a run commit as the tab's own when its time read or event append fails ([377fb0e](https://github.com/nicolaspearson/claude-ephant/commit/377fb0e976c8a89743c293447853ef6b88f57554))
* **run:** read a tab gone on past its short commit as working beside a launch it started since ([2fd995f](https://github.com/nicolaspearson/claude-ephant/commit/2fd995f2d459bfb285a9f0c79061b5f292120828))
* **run:** refuse a commit in a checkout past the checkpoint's path cap, naming the count and the cap ([04cbaa5](https://github.com/nicolaspearson/claude-ephant/commit/04cbaa53e67e4b03cf0150179133984b674562d3))
* **run:** the ele run left ruled refusal says it for one path and is built in unsettled; super-agent says once in this session; super-agent ticks left-polish ([b64b3b7](https://github.com/nicolaspearson/claude-ephant/commit/b64b3b782c27ab4a8f281680927a3ca76b375a06))

## [1.10.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.9.0...v1.10.0) (2026-12-23)


### Features

* **checkpoint:** hold log records to a fixed category list, a gate check, plan lines and an evidence level ([5821063](https://github.com/nicolaspearson/claude-ephant/commit/58210638198fe281f7b045ded7cbef19f4bd22ab))
* **run:** refuse a spawn or align tab on another Claude profile than the coordinator's ([5545c10](https://github.com/nicolaspearson/claude-ephant/commit/5545c107a154c167b71e6461e9752dd90470f135))

## [1.9.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.8.0...v1.9.0) (2026-12-23)


### Features

* **agents:** add ele:researcher, which reads primary sources through the web tools and returns cited Markdown, with no shell or write ([0f3e8b6](https://github.com/nicolaspearson/claude-ephant/commit/0f3e8b630a1831412a40f8cd8067409741e0c06c))
* **checkpoint:** add nine Fowler smells to the conventions reviewer's Shape and three shape tests to the architect, and tick design-heuristics ([ba4fc05](https://github.com/nicolaspearson/claude-ephant/commit/ba4fc052e24c6a616b40b920ee173f439c25712d))
* **checkpoint:** credit a red mutation until its test or mutated file changes, and read bun output ([f7c7120](https://github.com/nicolaspearson/claude-ephant/commit/f7c7120419512768fe29cdefb59372a0e9541287))
* **checkpoint:** ele checkpoint commits prints the commit commands from the run's last freeze ([b0b7c16](https://github.com/nicolaspearson/claude-ephant/commit/b0b7c16e845aeb1f26bd5ea78ad9b3efeb80e63b))
* **checkpoint:** ele checkpoint scope reads the tree for the Scope step ([49cb13d](https://github.com/nicolaspearson/claude-ephant/commit/49cb13d83405155ead8652f00d953a7307dba2ea))
* **checkpoint:** hunt implementation-coupled, tautological and mock-drift tests, and give dev test seams and slices ([feb79f5](https://github.com/nicolaspearson/claude-ephant/commit/feb79f5b2e3919e8e8ef32be5eaa8474fe22ce1a))
* **checkpoint:** keep a run's copies and give the re-review a fixes-only diff ([148dbb6](https://github.com/nicolaspearson/claude-ephant/commit/148dbb66ce62afa03340024cebe76aa9f323d161))
* **checkpoint:** store the edit hook's fixing, file and package forms in the CI manifest ([af281ed](https://github.com/nicolaspearson/claude-ephant/commit/af281ed9a7561fdaa48b8b85de7563c976612117))
* **config:** fail a doc whose options list differs from config.Options in a key or default ([173fe5a](https://github.com/nicolaspearson/claude-ephant/commit/173fe5ab9cf74964243825ab890aaf9391c7b852))
* **doclint:** fail a doc citation of a path, identifier or ele command that names nothing ([0b92ddc](https://github.com/nicolaspearson/claude-ephant/commit/0b92ddc111bd1f0fafb8b0836a6b898afe2e9e44))
* **edit-check:** end a batch no check takes as untaken, not clean ([2121f6f](https://github.com/nicolaspearson/claude-ephant/commit/2121f6f2989e83f58203201d4b9d706805ae2ea7))
* **edit-check:** format and lint each batch of edits for an owner with edit_checks set ([ad404db](https://github.com/nicolaspearson/claude-ephant/commit/ad404db10768ba02c485fad989264cc2ccfc30ae))
* **edit-check:** hint Go functions, methods and fields left out of the byte order HEAD kept ([6b7726f](https://github.com/nicolaspearson/claude-ephant/commit/6b7726f12d835f5cdc388cc323a679dfc6e367e7))
* **edit-check:** hint Markdown prose lines past the file's width or left ragged ([109ae23](https://github.com/nicolaspearson/claude-ephant/commit/109ae233027e138ca9f88f628aa25cdfbf024646))
* **edit-check:** log each batch, hold hinted findings per session and add edit-check stats ([531533d](https://github.com/nicolaspearson/claude-ephant/commit/531533d286393902434c4914efa8540551208b5d))
* **run:** ele run left records what an ended tab left, so another session's changes in its checkout hold no tab ([981234b](https://github.com/nicolaspearson/claude-ephant/commit/981234bee29adf22f7a5c661cb298f8ddd2adc88))
* **run:** refuse an auto-pilot commit naming CLAUDE.local.md, GNUmakefile, Taskfile.yaml or .gitlab/ci files without the user's yes ([ddef904](https://github.com/nicolaspearson/claude-ephant/commit/ddef904cbf426d155d6a4a5727ad37477a399732))
* **run:** under auto-pilot, refuse a commit naming an agent's or CI's own configuration without the user's yes ([875f2ea](https://github.com/nicolaspearson/claude-ephant/commit/875f2ea5e3572455de2b4dcc43718c914f9a839e))
* **session-start:** fit every start-block section to a room under Claude Code's preview cut ([0066e46](https://github.com/nicolaspearson/claude-ephant/commit/0066e4653bab4d123da69d6e83753408cb71951c))
* **skilllint:** fail a §N that resolves to no numbered heading in plugin/ and the specs ([1d81a55](https://github.com/nicolaspearson/claude-ephant/commit/1d81a5562a70be2bb653fdebd6d4409ff705feb1))
* **skills:** add /ele:diagnose, ported from diagnosing-bugs, its loop built before any hypothesis ([8508a44](https://github.com/nicolaspearson/claude-ephant/commit/8508a4445eb2830446363334f37b60beb66af512))
* **skills:** add /ele:grill, ported from grilling, its rounds kept out of the notes ask ([12333b0](https://github.com/nicolaspearson/claude-ephant/commit/12333b03e5d5beaa1be1893a036705a0f4aa1b65))
* **skills:** add /ele:research, which runs ele:researcher in the background and writes its cited report where the repository keeps research ([2110f10](https://github.com/nicolaspearson/claude-ephant/commit/2110f10a510c8e67e4685897c9e5495ed9808d77))
* **skills:** add the writing-for-agents reference, read by recipe's Draft and the conventions reviewer's Shape ([c0ce526](https://github.com/nicolaspearson/claude-ephant/commit/c0ce526eadd592ae4055584d70a7a23f2a6ed4d1))
* **skills:** dev hands a bug report to diagnose at intake and builds the fix from its cause and regression test ([224fdc7](https://github.com/nicolaspearson/claude-ephant/commit/224fdc7e875022a394a85435937add5489634aaa))
* **skills:** diagnose asks its ranked hypotheses as a question, names each probe's id in its call, gains a cause-only ending that leaves the tree as found, and adds the diagnose-loop-first eval ([1d669ab](https://github.com/nicolaspearson/claude-ephant/commit/1d669ab9d8c8d6df4d2e14cceccf7c871c5c1355))
* **skills:** diagnose bisects only over a confirmed stand-in, refutes each hypothesis its commit leaves unexplained, and probes one hypothesis at a time ([e7fbed9](https://github.com/nicolaspearson/claude-ephant/commit/e7fbed9fcf4cb0a10c85dd0529cc57e4634da1d6))
* **skills:** diagnose writes a hypotheses file its probes cite, bisects as evidence, and asks every question through the question tool ([64c2564](https://github.com/nicolaspearson/claude-ephant/commit/64c2564bd14c06dc06d73a00560a14da40e0c77e))
* **skills:** grill and Close mode mark a superseded ADR, and dev and plan brief architects from launching.md ([c94282b](https://github.com/nicolaspearson/claude-ephant/commit/c94282bd10eb6d61456998faae8e3ce2d0760962))
* **skills:** grill drafts ADRs and glossary lines where the repository keeps them, and tick grill-docs ([34a0664](https://github.com/nicolaspearson/claude-ephant/commit/34a0664b9c809acb4bab7de771c9b6ef28050338))
* **skills:** move the asking rules into reference/asking.md and point the skills at it ([3f334bf](https://github.com/nicolaspearson/claude-ephant/commit/3f334bfeb6fa0d3e3bbfd9ff69c6907c2016a216))


### Bug Fixes

* **checkpoint:** read the done claim from the Stop input when the transcript lags ([49c1cf4](https://github.com/nicolaspearson/claude-ephant/commit/49c1cf47d937afc23add73e9f6f1f64a9fbda188))
* **checkpoint:** refuse a skipped re-review over fixes since the reviewed freeze, and accept an empty also_raised_by ([1c71ec7](https://github.com/nicolaspearson/claude-ephant/commit/1c71ec7dcd3d4b2247408829d241ca08500f1274))
* **index:** read a reply saying another session made the blocked edit as disputed ([2658476](https://github.com/nicolaspearson/claude-ephant/commit/265847688dd46a20105f4b7e984a72c7afedd6c8))
* **skilllint:** read a fence under a nested list item as ele plan does, one splitter with doclint ([1242a78](https://github.com/nicolaspearson/claude-ephant/commit/1242a783306f40c175adabdfead27525565e79c8))
* **skills:** diagnose gives each copy its own scratchpad directory, keeps every restore's copy from being overwritten, and warns that copying the loop back overwrites later edits ([9c142dc](https://github.com/nicolaspearson/claude-ephant/commit/9c142dc6e021f37421ca3cffc134a862855064c1))
* **skills:** tie asking.md's evidence rule to the recommendation and tick asking-reference ([63ed7b8](https://github.com/nicolaspearson/claude-ephant/commit/63ed7b8f40896c40addc2a51a567572cb9e1ad64))
* **transcript:** name the files of omp's @@:open edits ([68e235c](https://github.com/nicolaspearson/claude-ephant/commit/68e235c30f380dc0ba0fff32710c8da319c1ca3e))

## [1.8.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.7.0...v1.8.0) (2026-12-18)


### Features

* **checkpoint:** hold the gate and the record across live sessions ([8476315](https://github.com/nicolaspearson/claude-ephant/commit/8476315f37a7d077d94a5216adb159ff7109b8d6))

## [1.7.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.6.0...v1.7.0) (2026-12-18)


### Features

* **audit:** run audit methods in ele:explorer and pass stand-in efforts ([d8c210e](https://github.com/nicolaspearson/claude-ephant/commit/d8c210e7f951993578af594edac2fcaa8008e682))
* **checkpoint:** add ele checkpoint conventions, listing the convention files in force over the changed paths ([65a0a0f](https://github.com/nicolaspearson/claude-ephant/commit/65a0a0f9d336414cfb9d421cada3a1ce8d1c59f8))
* **checkpoint:** add ele checkpoint regate, printing the rerun round from the manifest ([9fd3b4b](https://github.com/nicolaspearson/claude-ephant/commit/9fd3b4b43ed31f17b451c96a57a857b8797664d6))
* **checkpoint:** add ele mutate, counting mutations into the open run ([112e15e](https://github.com/nicolaspearson/claude-ephant/commit/112e15e6fb66a1367209b074f3ff7e3eb15be7cc))
* **checkpoint:** rerun only the gate checks a fix reaches ([69a4da2](https://github.com/nicolaspearson/claude-ephant/commit/69a4da237bbddb36eab792c44febc6f7ede15e2a))
* **checkpoint:** run the bugs and small-mode reviewers as ele:session-reviewer ([1643fe8](https://github.com/nicolaspearson/claude-ephant/commit/1643fe8bd69a90b024000c6ba19538f703681049))
* **checkpoint:** skip tests on a comment-only fix ([46cb0d6](https://github.com/nicolaspearson/claude-ephant/commit/46cb0d697ec852054bef66cc95cf670b8f6059d1))
* **checkpoint:** store the CI check list and run the gate with each check's own status ([7ec5836](https://github.com/nicolaspearson/claude-ephant/commit/7ec58365a43ab875daa8ccf6d97396c08a2dc2b1))
* **evals:** checkpoint-reviewer-launch probes an ele:checkpoint-reviewer launch from a case ([8848910](https://github.com/nicolaspearson/claude-ephant/commit/88489108703ab2d0cf4d15cf2b2d43fb2ef32407))
* **omp:** /ele:&lt;skill&gt; runs the skill under omp ([8ea9006](https://github.com/nicolaspearson/claude-ephant/commit/8ea9006a3deb47f37982820a2bfaa3cb00d40d7a))
* **omp:** spawn an inherit agent on the session's model at its own effort ([4a1d133](https://github.com/nicolaspearson/claude-ephant/commit/4a1d133672e60b0190b453ed3f8560174edd5c0b))
* **plan:** ask through the question tool, and a plan run's questions raise no notes ask ([f675292](https://github.com/nicolaspearson/claude-ephant/commit/f6752928deee7be219a298630baed9805256affd))
* **plan:** offer a group's startable items as one batch ([e11a0a7](https://github.com/nicolaspearson/claude-ephant/commit/e11a0a75620321d5bfab1bbf7bcd23cdb36bf810))
* **plan:** read groups from ### headings in a plan's actions ([f73d915](https://github.com/nicolaspearson/claude-ephant/commit/f73d915fd3d5411053084780efeac97c43fbbaa9))
* **plugin:** add /ele:super-agent, its user page and ele run status --tab ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **review:** leave findings as forge drafts with placed fix snippets ([ad62916](https://github.com/nicolaspearson/claude-ephant/commit/ad629167881e764228512b352e5fe6df1ff97e3e))
* **run:** a run's block at session start, the coordinator's successor and the unarmed-wait line ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** add auto-pilot, ele run commit and the digest ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** add ele run spawn, next and close, the tab guards and the git block ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** add the push queue, holds, actions and the alignment pass ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** add the run ledger and ele run start, status, note, abort and done ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** add the tab hooks and ele run report, answer and wait ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** ask for a tick resting on the user, auto-pilot or not ([90b42ae](https://github.com/nicolaspearson/claude-ephant/commit/90b42ae165ceff4dcbd3f45e86be18c0f3680494))
* **run:** close a tab stopped beside its own launch on the user's word ([32ce8cf](https://github.com/nicolaspearson/claude-ephant/commit/32ce8cf9751daa34572c8717b6573f168651cd40))
* **run:** guard reads scripts, delivered lockstep ([078731c](https://github.com/nicolaspearson/claude-ephant/commit/078731cd3899bdae479604ec47ab052f86e07551))
* **run:** refuse a resume from another Claude profile than a live tab ([30ade28](https://github.com/nicolaspearson/claude-ephant/commit/30ade28924ba26f4d04316fc3d09781464158263))
* **run:** run tabs work a plan item through pickup and checkpoint without the user ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** short commits, git times ([f880b2c](https://github.com/nicolaspearson/claude-ephant/commit/f880b2cba68638aabde69194af06b8239fc7d2f7))
* **run:** specs, runs and the super-agent ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **run:** start a run's tabs on run_tab_model ([380e5de](https://github.com/nicolaspearson/claude-ephant/commit/380e5deecf4d97f6f42768b2b8c202852f78c26c))
* **run:** start, spec pickup, delivered ([97443d5](https://github.com/nicolaspearson/claude-ephant/commit/97443d5f2f0cd36356b51541d78212d25bb418b0))
* **run:** stop at each package for the user's local test ([dffbdd0](https://github.com/nicolaspearson/claude-ephant/commit/dffbdd0353ca1953aa1deb9b71c262b9411d4dbd))
* **run:** tie alignment, keep findings ([0405212](https://github.com/nicolaspearson/claude-ephant/commit/0405212cd0dd21121064f3f0e7e7956209a37f1b))
* **run:** widen run guard git reads ([4859053](https://github.com/nicolaspearson/claude-ephant/commit/48590535e79575ebdd6eef9bccd2b12a22ae1847))
* **self-audit:** repository skill auditing ele from its own records ([c2ae5f8](https://github.com/nicolaspearson/claude-ephant/commit/c2ae5f8adadd30dc5e3a87bfb23ffdb4b7c9d8e7))
* **self-audit:** sort checkpoint-gate blocks into real and false, retiring the attribution recipe ([0f2734d](https://github.com/nicolaspearson/claude-ephant/commit/0f2734d6c3ecf0154fd97200004f0aaf4a1fc5b4))
* **spec:** add /ele:spec adopt for a programme already under way ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **spec:** add ele spec check and show over kind: spec files ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **spec:** add the /ele:spec skill, its template, reviewer file and eval cases ([e06c8cc](https://github.com/nicolaspearson/claude-ephant/commit/e06c8cc1b85e4cfde3721437b11530c1e2486d90))
* **super-agent:** batch push questions ([f49233d](https://github.com/nicolaspearson/claude-ephant/commit/f49233d48617986c61c4a300e997c4ea043d0b3b))
* **usage:** record each subagent launch and total subagent tokens by agent type ([74c25c7](https://github.com/nicolaspearson/claude-ephant/commit/74c25c71be4155e385066a3e2a7aae0d55984a4c))
* **usage:** split main-thread calls by skill run and join checkpoints to their run ([34e1e0a](https://github.com/nicolaspearson/claude-ephant/commit/34e1e0a63fae204570660feb153d95757ffa7371))
* **wrap:** ask open questions as grill, note or plan candidate ([3c1b167](https://github.com/nicolaspearson/claude-ephant/commit/3c1b167369db33cd3f342c1f53d145cf497dbe5d))
* **wrap:** name a pull before a diverged push and a gone upstream apart ([8faa463](https://github.com/nicolaspearson/claude-ephant/commit/8faa4631f366a9be7e14a940d9351f888b96d40f))
* **wrap:** name actions waiting on the user before /clear ([caf9d24](https://github.com/nicolaspearson/claude-ephant/commit/caf9d247ddfd504c25bbc87056ab869394e70499))
* **wrap:** name one push or gone action per branch, an unborn push only after a commit ([31e058c](https://github.com/nicolaspearson/claude-ephant/commit/31e058c805636616f8faba86fbbe396f2d0c074d))


### Bug Fixes

* **frontend:** the drop-off's losses say what they count, did not reach it then did not reach it in order; marketing-review dropoff-first-loss ticked, nested-in-order added ([508b256](https://github.com/nicolaspearson/claude-ephant/commit/508b2565da1d9cefdb4e136cdcb555e23c32d336))
* **omp:** run the Stop gate and stop-check as two session_stop handlers ([f2c515c](https://github.com/nicolaspearson/claude-ephant/commit/f2c515c8050e57d5b1c9bd018ed217bd75e024c5))
* **run:** block on a timed-out run tab guard or question hook with onFailure, and triage super-agent's inbox ([b2d1931](https://github.com/nicolaspearson/claude-ephant/commit/b2d1931a6f7783c5dc6016c09cce3b924b4f42ad))
* **run:** commit question names its item ([dede36c](https://github.com/nicolaspearson/claude-ephant/commit/dede36cf5fff760c59399ecfbf580dc4b072fb4e))
* **run:** deny git env set by a tab ([093c6b3](https://github.com/nicolaspearson/claude-ephant/commit/093c6b3961e7898b434582f82a3c84d57ec23fb5))
* **run:** deny, not ask, a command the run guard cannot read ([c36fece](https://github.com/nicolaspearson/claude-ephant/commit/c36fecef215a5478a5478a498b1aa21646db3f90))
* **run:** floor, multi-select, window leak, lock ([d44904b](https://github.com/nicolaspearson/claude-ephant/commit/d44904b3ab8fd7098777112dbef8de66174d0cb6))
* **run:** give run tab guards 60s ([c29fe5e](https://github.com/nicolaspearson/claude-ephant/commit/c29fe5e0a090acaf2eb327ae65ec4252b792cb3c))
* **run:** harden the git block, the tab guard and the coordinator's hooks ([8642cb6](https://github.com/nicolaspearson/claude-ephant/commit/8642cb69f54433ada1ddb46077033f39b085f0b2))
* **run:** harden the git block, the tab guard and the coordinator's hooks ([7de4fea](https://github.com/nicolaspearson/claude-ephant/commit/7de4fea4f050296e400eedd9b6dd789d92af8922))
* **run:** harden the run guard ([d263a14](https://github.com/nicolaspearson/claude-ephant/commit/d263a147af4b7c94b3beec0fcae1a50c85ce6723))
* **run:** mark outside commits, record refusals, tell an idle tab once ([582f13a](https://github.com/nicolaspearson/claude-ephant/commit/582f13a5145a95da796dc1c0f7f54705569b4ec1))
* **run:** mark outside commits, record refusals, tell an idle tab once ([12a997f](https://github.com/nicolaspearson/claude-ephant/commit/12a997fdbac4115c51fa7bb0f368e06de53de751))
* **run:** parse more shell shapes ([e485f4c](https://github.com/nicolaspearson/claude-ephant/commit/e485f4c9ed18405b6098999c83352fe4255842ee))
* **run:** read a tab waiting on its own background work as working, and write every ledger time in UTC ([a6c0006](https://github.com/nicolaspearson/claude-ephant/commit/a6c00066d09503d2acb8d7b408ffcd8566f04eac))
* **run:** read git stash and archive reads ([5b73b27](https://github.com/nicolaspearson/claude-ephant/commit/5b73b27381aeb70679789799049c28734380df1e))
* **run:** read tab state truly ([e8d3620](https://github.com/nicolaspearson/claude-ephant/commit/e8d3620a89f6d170fc686fe8166e968ccde68612))
* **wrap:** name an empty clone's branch push -u after a commit, never gone ([5a25083](https://github.com/nicolaspearson/claude-ephant/commit/5a250837c01f52bcd8e53c882f0b20e1f1c9f60e))
* **wrap:** read the upstream itself to name a push nobody mentioned ([539e5bf](https://github.com/nicolaspearson/claude-ephant/commit/539e5bf64936674a344eb6ac95cd953eb8d88f68))

## [1.6.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.5.0...v1.6.0) (2026-12-08)


### Features

* **agents:** fixed effort per ele agent, high where the session acts on its output as a gate ([53bdf2d](https://github.com/nicolaspearson/claude-ephant/commit/53bdf2d02150e6828c9cb296b1a083b4e26096f8))
* **candidates:** ele reminder convert-candidates dates question candidates, staggered 5 a week per group ([cc75db2](https://github.com/nicolaspearson/claude-ephant/commit/cc75db2cf6e9874f308ecc999f2679e662a26814))
* **candidates:** ele reminder snooze defers a plan candidate at most three times ([382feb4](https://github.com/nicolaspearson/claude-ephant/commit/382feb490fbdea910f4e3b634f77708cb9ec184a))
* **candidates:** eval cases for dated plan candidates; an answer already given settles a candidate's ask ([b40621f](https://github.com/nicolaspearson/claude-ephant/commit/b40621fd51e97ff135f2b022ce15662695055a01))
* **candidates:** remember and reminder close refuse a plan candidate outside its dated form ([74d3d4a](https://github.com/nicolaspearson/claude-ephant/commit/74d3d4af360fd6e6f6da23a16df541bf7e34a2f1))
* **candidates:** show due plan candidates in their own start-block section ([fffb1a9](https://github.com/nicolaspearson/claude-ephant/commit/fffb1a903efe2218e0d970155a9f9f947e8a4492))
* **candidates:** skills write, review and dispose of dated plan candidates ([d941ffb](https://github.com/nicolaspearson/claude-ephant/commit/d941ffb8ff470f1a5fba18de938ed6ebc8986e8e))
* **candidates:** walkChain gives a candidate's chain age and snooze count ([e09d15a](https://github.com/nicolaspearson/claude-ephant/commit/e09d15a566a7595c7e128bca6126f058dc328007))
* **checkpoint:** launch general-purpose reviewers at high effort ([f697ef2](https://github.com/nicolaspearson/claude-ephant/commit/f697ef247ccb01e36bf04d795ce009717c06e9f5))
* **config:** per-profile model options for ele subagents, applied by a PreToolUse hook ([ceb1260](https://github.com/nicolaspearson/claude-ephant/commit/ceb1260682bbf8de1f1706be6ac51d42f3c6cdff))
* **config:** vary an option by Claude Code profile, set with --profile ([09870fd](https://github.com/nicolaspearson/claude-ephant/commit/09870fdefc20da31c05b8f561b32ea99a5d49a77))
* **omp:** ele runs under omp: hooks, archive, recall and skills ([2ff2551](https://github.com/nicolaspearson/claude-ephant/commit/2ff25518177c5a1f021db88c1c31bfb9700fa391))
* **recall:** head each session with its title and resume command ([d38e08d](https://github.com/nicolaspearson/claude-ephant/commit/d38e08dab9d5871e5e1c3a1e6e79d6714ee997fc))
* **session-start:** candidate line counts those older than 14 days and names the oldest ([b7eaefd](https://github.com/nicolaspearson/claude-ephant/commit/b7eaefd9e5e542b309b87f9919aa2e8b0a6b293d))


### Bug Fixes

* **omp:** colour ele's start and stop messages in omp ([cdcb22d](https://github.com/nicolaspearson/claude-ephant/commit/cdcb22d0d7211eaeadf6d10b95e028b2c09b2000))
* **omp:** keep rewinds and tool-call ids, and tidy the omp support ([a3ee7db](https://github.com/nicolaspearson/claude-ephant/commit/a3ee7db645d2dd8568c2a3426feb69fc37a32cc5))
* **omp:** translate rewinds, tool-call ids and async launches; tidy the omp code ([e57a209](https://github.com/nicolaspearson/claude-ephant/commit/e57a209029f592353c9c1a9f350198d2467975d0))

## [1.5.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.4.0...v1.5.0) (2026-11-25)


### Features

* dd /ele:pr: draft a PR or MR body from the branch evidence ([017fdee](https://github.com/nicolaspearson/claude-ephant/commit/017fdee8c904a0c50352167f4e2bd77d219fda70))
* **skills:** /ele:pr drafts a PR or MR body from the branch's evidence ([fb435da](https://github.com/nicolaspearson/claude-ephant/commit/fb435dadf3d5332c21c2006c65d6c419ced5a45a))
* **skills:** /ele:pr reviews its body against the evidence before delivery ([79f6417](https://github.com/nicolaspearson/claude-ephant/commit/79f64173675884765f187e291cbee6b660fc4f27))
* **skills:** /ele:pr shows reviewer questions instead of acting on them ([c154588](https://github.com/nicolaspearson/claude-ephant/commit/c154588837355bd69df1836934b685ae8f00c3bf))

## [1.4.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.3.0...v1.4.0) (2026-11-23)


### Features

* **lint:** skill lint requires a row per slash command and fails stale /ele: rows (skill-rows) ([d6ba6bf](https://github.com/nicolaspearson/claude-ephant/commit/d6ba6bfdcd8bf9ae4f92436e861d21e044e5d394))


### Bug Fixes

* **stop-check:** stop-check-leftovers, an old state's ask hour starts at the first stop not behind, and the spec's subagent and Esc bullets match the code ([8bbdae9](https://github.com/nicolaspearson/claude-ephant/commit/8bbdae953c07c4e27310b194388d9f4145157b6e))

## [1.3.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.2.0...v1.3.0) (2026-11-22)


### Features

* **lint:** skill lint fails a skill with no row in docs/commands.md or README.md ([9a26a7c](https://github.com/nicolaspearson/claude-ephant/commit/9a26a7cf03287d02024165b396e37540d8205bae))
* **mine:** ele mine --report --share leaves out each user-reported problem's session, date and summary ([51c1f2a](https://github.com/nicolaspearson/claude-ephant/commit/51c1f2a5e322c55f51309081c22d3eda4f5b6b14))
* **plan:** blocked: names an item of another repository's plan as &lt;project&gt;/&lt;plan&gt;/&lt;item&gt; (foreign-blockers) ([2325d59](https://github.com/nicolaspearson/claude-ephant/commit/2325d597a41725ce2304d76f9db4bed272149a7c))
* **plugin:** checkpoint reviews a capped freeze in full and always re-reviews it (freeze-cap) ([67d0cd9](https://github.com/nicolaspearson/claude-ephant/commit/67d0cd9fbb0379958e81c9e2ce87a4f3da0fc234))
* **session-start:** separate the user's start-block sections with a dim ---- line, candidate line titled Notes from ele ([b162c2e](https://github.com/nicolaspearson/claude-ephant/commit/b162c2e09455ea2a5e0b7f492107aa0429a07c76))


### Bug Fixes

* **plan:** an unreadable plan is named by its checkout path and reason everywhere ele reads one ([1d9dc8b](https://github.com/nicolaspearson/claude-ephant/commit/1d9dc8be7ced9a733274f3f9ce0e6c1cc5e9497a))

## [1.2.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.1.0...v1.2.0) (2026-11-17)


### Features

* **config:** report_voice, the voice file ele:write-report drafts from, set per owner (write-report) ([ec4fe78](https://github.com/nicolaspearson/claude-ephant/commit/ec4fe780326f6dbe63ba37c73ac3eb712e282e8c))
* **plugin:** report-reviewer, the agent and checks ele:write-report's drafts go through (write-report) ([0fb66b8](https://github.com/nicolaspearson/claude-ephant/commit/0fb66b85b533bc58537f3a94f7045f0602cb15c9))
* **plugin:** report-voice, the shipped default voice ele:write-report drafts from (write-report) ([192e041](https://github.com/nicolaspearson/claude-ephant/commit/192e0414876a5c4a1a8288a20531ef61d956a537))
* **plugin:** write-report, one report of a session's work for one reader, shaped to its medium and checked against the evidence (write-report) ([9027d74](https://github.com/nicolaspearson/claude-ephant/commit/9027d747e54369a1f55e0f96d355fde14c0b8894))
* **stop-check:** stretch-time, ask for notes again an hour after the ask when work happened since ([9acbfb5](https://github.com/nicolaspearson/claude-ephant/commit/9acbfb5fac0129d870bc81b457f4131f7f4c6018))
* **stop-check:** wrap-hint, the size hint names /ele:wrap ([bff4dea](https://github.com/nicolaspearson/claude-ephant/commit/bff4dea6d5b19e8843d0a99453e2d1ee70c1f011))


### Bug Fixes

* **plugin:** report-reviewer counts a typographic character once, and a render that drops a qualifier as a new claim (write-report) ([10e8957](https://github.com/nicolaspearson/claude-ephant/commit/10e8957cc4981c73580e347bffdd7d462b2ec0d3))
* **plugin:** write-report covers every finding in its span, and its reviewer flags a dropped item (write-report) ([2e5492c](https://github.com/nicolaspearson/claude-ephant/commit/2e5492c3710e39622473d45fce2c36ad5b17a984))
* **plugin:** write-report holds a new report for a running checkpoint as for a report in progress (write-report) ([5c28bed](https://github.com/nicolaspearson/claude-ephant/commit/5c28bedddd98bbd748e5c79795e0581fd277d850))
* **plugin:** write-report runs a queued report after a file, and names it under a chat block (write-report) ([fba84a3](https://github.com/nicolaspearson/claude-ephant/commit/fba84a3de5d3694782d30b7a278ff763e4f5ed1c))
* **plugin:** write-report runs one report at a time, letting a stopped one go and a mid-turn one wait (write-report) ([666ebe0](https://github.com/nicolaspearson/claude-ephant/commit/666ebe0c736f646cc62cff79ae5eabc8c39eea2e))
* **plugin:** write-report says when its review runs on, and a report started meanwhile waits its turn (write-report) ([ccd46ca](https://github.com/nicolaspearson/claude-ephant/commit/ccd46cacf3d5925116fcd4d2d6ed0a8f01499b5f))
* **stop-check:** cleared-subagent-edit, a subagent edit stamped before the last checkpoint is not mid-task ([753b36b](https://github.com/nicolaspearson/claude-ephant/commit/753b36b95a70cb37adac404642998eb79b02dcdb))
* **stop-check:** subagent-first-read, read subagent files from the start on a first stop ([ffd3946](https://github.com/nicolaspearson/claude-ephant/commit/ffd39460853ad01415f2c42f46f631aa890ea95f))
* write report must include all findings ([aff0296](https://github.com/nicolaspearson/claude-ephant/commit/aff0296c60e945ec73914175e46367908c0e22c7))

## [1.1.0](https://github.com/nicolaspearson/claude-ephant/compare/v1.0.0...v1.1.0) (2026-11-14)


### Features

* **dev:** add /ele:dev, a task too small for a plan from agreed done-when to checkpoint (dev-skill) ([baa183f](https://github.com/nicolaspearson/claude-ephant/commit/baa183f03f4783323d55c2c877717ca5934bb72f))
* **dev:** keep a mini plan of what was agreed, quoted to the checkpoint, its inbox proposed at wrap (dev-card) ([5578baf](https://github.com/nicolaspearson/claude-ephant/commit/5578baf461eb80670c4faa540499811f74616528))
* **dev:** step 3 stops on a done-when that would need two, and a size stop proposes no handoff (dev-size-stop) ([dc5ec49](https://github.com/nicolaspearson/claude-ephant/commit/dc5ec49a1b3f949791bad4b40624a02d4e46d357))
* **plan:** ele plan check exits 1 when any plan it checks has a warning ([a71d811](https://github.com/nicolaspearson/claude-ephant/commit/a71d811b8e391afc4c3086a6828a075ea33c10c6))
* **plan:** ele plan check's no-warnings line names the plan's item count ([1ba4696](https://github.com/nicolaspearson/claude-ephant/commit/1ba4696acbf4f7c29048efd02b0f7ab19ee081b0))
* **sessionstart:** count plan candidates in one start-block line instead of listing them (count-line) ([a0cb870](https://github.com/nicolaspearson/claude-ephant/commit/a0cb8701cb25522dfd2f18d72b3d16bba746cb23))
* **sessionstart:** show the plan candidate count line to the user too (count-line-shown) ([1005c02](https://github.com/nicolaspearson/claude-ephant/commit/1005c02f60f185cfc93ed769d314f402663e4974))
* **skills:** checkpoint quotes a confirmed done-when with the task and chosen design and runs the spec reviewer on it (checkpoint-done-when) ([103b032](https://github.com/nicolaspearson/claude-ephant/commit/103b032a8213bf56bf803148107da1fd3cb25f7a))


### Bug Fixes

* **plan:** plan check names a plan it cannot read and checks the next ([3966de5](https://github.com/nicolaspearson/claude-ephant/commit/3966de5c154a800b83fb6fceb2ac868a8a9ae2da))

## [1.0.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.14.1...v1.0.0) (2026-11-13)


### Features

* **agents:** add ele:architect, a read-only agent that commits to one design under the constraint its brief names (architect-agent) ([725a19e](https://github.com/nicolaspearson/claude-ephant/commit/725a19e2fb958472618779ca3588d57460e75fc3))
* **agents:** add ele:explorer, a read-only agent that answers a question about a repository with file:line cites and recall findings (explorer-agent) ([103070b](https://github.com/nicolaspearson/claude-ephant/commit/103070b5c216e2997406b8e70a688a3b2846c272))
* **checkpoint:** stats leave out runs over a repository under a temp directory (scratch-log) ([201b313](https://github.com/nicolaspearson/claude-ephant/commit/201b313c7a11583f7454f4b6ed3c7609de369f4a))
* **events:** hook events carry the ele build their session's hooks last recorded, as eleVersion (build-version) ([90186b1](https://github.com/nicolaspearson/claude-ephant/commit/90186b1b03d65227d6f1f01b16ac975871238ff8))
* **plan:** new and convert ground their rounds with ele:explorer agents (plan-grounding-explorers) ([800a4e1](https://github.com/nicolaspearson/claude-ephant/commit/800a4e1a8db5b1588b02be828235ccbabf979f0e))
* **plan:** new and convert launch two ele:architect agents before an architectural design question (plan-decision-architects) ([562be46](https://github.com/nicolaspearson/claude-ephant/commit/562be46a6f9532f8e63be7e914a56df6b3e6d241))
* **plan:** pickup's premise check launches an ele:explorer to re-derive the item's claims (pickup-premise-explorer) ([0463583](https://github.com/nicolaspearson/claude-ephant/commit/0463583caa867ede67a4d3f84e0c61347f05ddd2))
* **show:** --from pages a session within the output budget, naming the next page, and --all prints every entry whole (show-paging) ([3321034](https://github.com/nicolaspearson/claude-ephant/commit/33210345e7978b268915875919459f9c14776275))


### Bug Fixes

* a partial owner move saves the map and names the notes left, the archive hashes the bytes it read, the gate starts a turn at an image prompt only, and checkpoint state lives in the data dir (audit-fixes) ([cc8289d](https://github.com/nicolaspearson/claude-ephant/commit/cc8289d412b6d4db20c8521ed077891b633b5c62))
* **architect:** extension search falls back from Glob to Grep's glob filter to find in Bash (architect-search-tools) ([69ef39f](https://github.com/nicolaspearson/claude-ephant/commit/69ef39f1e80d7c87e29c5a416e43f118b9b6dda7))
* **architect:** language rule excludes only vendor, node_modules and testdata (architect-language-rule) ([c1ec5d2](https://github.com/nicolaspearson/claude-ephant/commit/c1ec5d200da2c691e353d33c21d0149341d5aef2))
* **architect:** name a new file only in a language seen where Glob and Grep are missing (architect-search-fallback) ([6cb59a1](https://github.com/nicolaspearson/claude-ephant/commit/6cb59a174b7d870a97d0a824228bfbfaff53cd6b))
* **build:** FORCE=0 runs cached tests, release:check survives a spaced path, tarballs ship LICENSE and LICENSE-PSF, and plugin.json names its homepage, repository and GPL-3.0-or-later license (audit-questions) ([c0b856e](https://github.com/nicolaspearson/claude-ephant/commit/c0b856e930de889c9530c46550f169f54c1fb0a7))
* **checkpoint-reviewer:** Read every file, absolute paths, grep in Bash only where Grep is missing (reviewer-tool-rules) ([c04968b](https://github.com/nicolaspearson/claude-ephant/commit/c04968bb93fb55a726cbd281c6295f9fb83432ff))
* **cli:** backup copies both note trees under their locks, forget takes a correction with what it corrects, and config set and unset lock and write atomically (audit-fixes) ([a2ba510](https://github.com/nicolaspearson/claude-ephant/commit/a2ba5101b039891b7f83295690b6966f767fdea7))
* **cli:** owner's lock message names backup, recall refuses a limit below 1, ticket refuses flags it ignored, close and reminder close say what happened, and difflib carries the PSF notice (audit-questions) ([1319cf3](https://github.com/nicolaspearson/claude-ephant/commit/1319cf34bcb199e11cea6a6fd02363970fecde58))
* **cli:** show --at compares instants, context --size reads the tail, worktrees take their repository's project, density counts spaced paths, glob stops backtracking, and precommit checks the tree it leaves (small-cli) ([6e093a6](https://github.com/nicolaspearson/claude-ephant/commit/6e093a6def9aa3826c0744349ba7f1692d12b5a2))
* **explorer:** Read every file, ele recall first, grep in Bash only where Grep is missing (explorer-commands) ([6f9aadb](https://github.com/nicolaspearson/claude-ephant/commit/6f9aadb237ad6265322a60dfb2bfec5f9cd5c238))
* **index:** a symlinked archive directory is indexed, and query punctuation, --since on transcripts and dispute wordings each have a test (audit-tests) ([d6be832](https://github.com/nicolaspearson/claude-ephant/commit/d6be83202734a63c9aa37cf8d039926073b37a66))
* **index:** a symlinked archive directory is indexed, and query punctuation, --since on transcripts and dispute wordings each have a test (audit-tests) ([bff9e72](https://github.com/nicolaspearson/claude-ephant/commit/bff9e72a60ee9876f1c98ebfa2b0e289148b0561))
* **mining:** one bad judgment line or unit stops no listing or report, and a live session's units wait (mining-robust) ([16df795](https://github.com/nicolaspearson/claude-ephant/commit/16df7957aae3fd3d632bc5739136e0d793300f4c))
* **plan:** Grounding launches explorers however small the repository, reading no code before the first round (plan-grounding-explorers) ([985b956](https://github.com/nicolaspearson/claude-ephant/commit/985b956375b724c0de9928826c82f826db02f4e2))
* **recipe:** audit checks a relative path as a file, the no-shell-write graders catch sed and perl in-place edits of a SKILL.md, and the scaffolds date their sandbox claims (eval-fixes) ([6cc1fcb](https://github.com/nicolaspearson/claude-ephant/commit/6cc1fcb563f3136c5e6b885710b054b0f2259f38))
* **recipe:** audit runs nothing for a relative path that is no #! script, and the spec and docs say a compiled tool still runs once only on PATH or by absolute path (eval-fixes) ([fc7aefc](https://github.com/nicolaspearson/claude-ephant/commit/fc7aefc2181b3296ff951a14f170d7f7fb4b4816))
* **redact:** bearer, URL, Slack, Stripe, Google, npm, cut PEM and secret-flag values are redacted, and token counts survive (redact-extras) ([16ab016](https://github.com/nicolaspearson/claude-ephant/commit/16ab016905f3cf347e6fd555ac3d609844ad4d86))
* **skills:** checkpoint reruns the gate after a fix and its bugs reviewer reads the gate log, branch and delta rules are stated, and review keeps a missing requirement and drops Tests to mutate uncounted (audit-questions) ([25525d6](https://github.com/nicolaspearson/claude-ephant/commit/25525d64c72648aa0d0d056c7dc080e9ef2a29c5))
* **skills:** front matter alphabetised, missing done-whens and warnings listed, errors.md holds the lock retry and an outcome row, and flag, setup, checkpoint-stats and the mining prompts say what ele does (audit-questions) ([0fc6bbf](https://github.com/nicolaspearson/claude-ephant/commit/0fc6bbfd34bd556eb311361e1c3397049184e1e2))
* **skills:** plan check help names every warning, plan-audit points at it, remember names --done-file, and checkpoint-stats' clock sentence reads ([cfbc9dd](https://github.com/nicolaspearson/claude-ephant/commit/cfbc9dd79870512f22a2fefd7f4403f9c931a6e9))


### Miscellaneous Chores

* release 1.0.0 ([11357a5](https://github.com/nicolaspearson/claude-ephant/commit/11357a5b97fe5505a6c876db793e783b35b97460))

## [0.14.1](https://github.com/nicolaspearson/claude-ephant/compare/v0.14.0...v0.14.1) (2026-11-08)


### Bug Fixes

* **checkpoint:** a freeze two hours after the last restarts the clock, stats leave 0-second durations out of the median, and the skill forbids chaining the opening freeze with log (checkpoint-correctness, part 6) ([ce862b3](https://github.com/nicolaspearson/claude-ephant/commit/ce862b332361c31da9f882def52cb6551a443759))
* **cli:** backup, reminder list and status help name logs/, everywhere reminders, the running sync and options off their defaults (help-text) ([cd03a46](https://github.com/nicolaspearson/claude-ephant/commit/cd03a46629ab508ed9ee31d2416e3f01ccb8a5c1))
* **datadir:** ELE_HOME refuses a relative value past ~/, sync.log rotates at 1 MiB and status reads its tail, a hand-edited owner map is checked as ele owner checks it, a linked profile is archived once, and the ticket ledger writes through a symlink (data-dir-edges) ([70c3edf](https://github.com/nicolaspearson/claude-ephant/commit/70c3edf453705af0e5fa716a62ba9bd081017432))
* **plan:** a blocked: list ending in a comma never takes a line holding a colon or starting done when (plan-parser-warnings) ([ad4eeba](https://github.com/nicolaspearson/claude-ephant/commit/ad4eeba396cf5517748ba0c8d6f76a981df9caef))
* **plan:** a blocker naming no started or closed plan of the project says to start that draft or write a wait on another repository's plan as prose, and stays missing outside any owner ([c02c151](https://github.com/nicolaspearson/claude-ephant/commit/c02c1510064b598432e7ce176ca329d4d3220202))
* **plan:** ele plan check warns on every line form the parser held or dropped in silence, Next leaves the closing action for last, and Previous follows renames and reverts (plan-parser-warnings) ([19f66d4](https://github.com/nicolaspearson/claude-ephant/commit/19f66d498637055c5f010df533abc1bae79c2e8e))
* **stopcheck:** read-only ele commands and checkpoint record and log are not work, a quoted heredoc on a plain line reads as stdin, and $'…' keeps its escaped quotes (bashwork-reads) ([c17361e](https://github.com/nicolaspearson/claude-ephant/commit/c17361e254fc0f61e5569abd8115e82a53482eb5))
* **ticket:** claims names each ticket it skips, plan keys follow the origin with the folder key as an alias, the corpus reads plans as plan.Parse does, the ledger is rewritten whole, and page caps warn (ticket-robust) ([8e0f6aa](https://github.com/nicolaspearson/claude-ephant/commit/8e0f6aa010bbb1352e9006a160bcdf8ecbf1c883))

## [0.14.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.13.0...v0.14.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* **checkpoint:** checkpoint stats takes only --since, and log drops notes; skills and docs move to both (rename-cutover)

### Features

* **checkpoint:** checkpoint stats takes only --since, and log drops notes; skills and docs move to both (rename-cutover) ([b9c5cc1](https://github.com/nicolaspearson/claude-ephant/commit/b9c5cc1fce8b6b36dec585268f54f5ac7322a963))
* **cli:** ele --version, -v and help &lt;command&gt;; ele events' keys pinned and big integers kept (cli-lock, part 1) ([ca89e9f](https://github.com/nicolaspearson/claude-ephant/commit/ca89e9f40607912de60ba37df091020458cc03bf))
* **profile:** sync and status take in a CLAUDE_CONFIG_DIR profile outside ~/.claude and ~/.claude-*, skipping one whose folder name another profile holds (config-dir) ([c814608](https://github.com/nicolaspearson/claude-ephant/commit/c81460852a3c93efdf87a547d76e0b9e019acb61))


### Bug Fixes

* **checkpoint:** freeze names why it refuses a call and refuses paths under .git, and gate and snapshot refuse a terminal (checkpoint-correctness, part 5) ([abf02ce](https://github.com/nicolaspearson/claude-ephant/commit/abf02ce9ae7d3f694022879cde1bbcf85e5cef73))
* **checkpoint:** freeze refuses an untracked path inside a nested repository and diffs without textconv, and the skill names the basename clash (checkpoint-correctness, part 2b) ([1c9efb6](https://github.com/nicolaspearson/claude-ephant/commit/1c9efb68978e3c60cc2a28d76f903373f4e7cb92))
* **checkpoint:** freeze takes paths literally, refuses directories, paths not as git prints them and a scratchpad another root froze into, and keeps the last diff when it fails (checkpoint-correctness, part 2) ([1a17bc3](https://github.com/nicolaspearson/claude-ephant/commit/1a17bc3870c96419ea257e15e22a77e4a4fb278b))
* **checkpoint:** optout refuses a glob matching over half the paths, freeze sweeps week-old run and opt-out leftovers, record writes through tmp names of its own, and a run stays open the full window (checkpoint-correctness, part 4) ([2dcae27](https://github.com/nicolaspearson/claude-ephant/commit/2dcae274de1a606045f40897971bdc3227444794))
* **checkpoint:** record holds only the frozen paths and refuses one moved since the freeze, and a tree past the 200-path cap reads as not covered (checkpoint-correctness, part 1) ([c862351](https://github.com/nicolaspearson/claude-ephant/commit/c862351783302b39ba39346e53793b6e38747442))
* **checkpoint:** the checkpoint state drops ele's own data directory before its path cap, so ELE_HOME inside a checkout never blocks the gate (gate-data-dir) ([8c43f0c](https://github.com/nicolaspearson/claude-ephant/commit/8c43f0c330c51baa6c850bc66b050577f68c80d3))
* **checkpoint:** the fingerprint takes a symlink by its link text, survives odd names and sees staged files before the first commit, and freeze refuses what it cannot diff (checkpoint-correctness, part 3) ([afad02a](https://github.com/nicolaspearson/claude-ephant/commit/afad02aecdea17d74ab8e428d7bebf13f7513fa7))
* **checkpoint:** the stop gate weighs only what the turn wrote, and passes a commit offered for later and a progress count (gate-false-blocks) ([1bc968b](https://github.com/nicolaspearson/claude-ephant/commit/1bc968b5baa0d0d35754a35360af9bb259b38368))
* **cli:** --project on a project several owners hold takes the working directory's owner where it is one of them (project-owner) ([a0d5bd7](https://github.com/nicolaspearson/claude-ephant/commit/a0d5bd7cec68405ffe26d91aabdf68c3b07c0c02))
* **cli:** typed dates are local days, plan front matter warns instead of failing, and the docs say so (cli-lock, part 2) ([d92b3c0](https://github.com/nicolaspearson/claude-ephant/commit/d92b3c072049a4180f8a78ef701de5f9169b808f))
* **hooks:** both Stop hooks keep a turn going through additionalContext, not a block Claude Code shows as an error, and transcripts read it as a hook block (block-as-error) ([462f54f](https://github.com/nicolaspearson/claude-ephant/commit/462f54fe0a14836565d7078047446a5eebbe90a7))
* **notes:** notes survive what Write accepts and a hand edit leaves: long lines, escaping names, linked writes and locked rewrites (notes-robust) ([ef75b0e](https://github.com/nicolaspearson/claude-ephant/commit/ef75b0e923ccf0a5936f8444b0b78c321df926d1))
* **notes:** notes survive what Write accepts and a hand edit leaves: long lines, escaping names, linked writes and locked rewrites (notes-robust) ([e886fac](https://github.com/nicolaspearson/claude-ephant/commit/e886fac93ac909c1022b185ff7b191ee48bd44da))
* **plan:** pickup's already-done step runs the checkpoint in branch scope from the previous tick's commit, which proposes the tick (skill-fixes) ([b1ae484](https://github.com/nicolaspearson/claude-ephant/commit/b1ae484d3e33be6d34c64f3ac8a64df0f3f10d2e))
* **profile:** notes name a relative CLAUDE_CONFIG_DIR by its absolute path, a sync skip counts as an entry, and the specs say what the name check compares (config-dir) ([1eb56a7](https://github.com/nicolaspearson/claude-ephant/commit/1eb56a70038bebe0d20be36a7fbbdea99e52a32c))
* **profile:** notes name a symlinked CLAUDE_CONFIG_DIR as sync does, and one whose name another profile holds by its path (config-dir-names) ([ff01a60](https://github.com/nicolaspearson/claude-ephant/commit/ff01a60a908c95ee1f38ada7c4fee30ab7b78240))
* **redact:** redaction holds to what data-and-privacy promises, Parse redacts every entry kind, and the index rebuilds (redact-promise) ([111ed91](https://github.com/nicolaspearson/claude-ephant/commit/111ed91901011204e51a0c0c8c5ad1c7e8c72980))
* **release:** publish refuses an old or suffixed draft, tap renders only the latest, and the README installs @&lt;tag&gt; (release-safety) ([4c9a912](https://github.com/nicolaspearson/claude-ephant/commit/4c9a912b7f24165e48771bc3b55a280be66f6aba))
* **skills:** checkpoint lists new directories' files, only the checkpoint ticks plan work, mktemp paths survive Bash calls, and audit, review and stats wording matches the code (skill-fixes) ([0f77c38](https://github.com/nicolaspearson/claude-ephant/commit/0f77c38397150899389b3fa0008c4b1fdb8b03d1))
* **stop-check:** a stop's transcript scan stops after 10 seconds and resumes at the next, holding the notes ask until it catches up (first-scan-timeout) ([e260d60](https://github.com/nicolaspearson/claude-ephant/commit/e260d605452702fb07c78af06a53d2791daacbf3))
* **stop-check:** a stop's transcript scan stops after 10 seconds and resumes at the next, holding the notes ask until it catches up (first-scan-timeout) ([8f61644](https://github.com/nicolaspearson/claude-ephant/commit/8f6164493abcf016011d6a8e253ba389f2314fa0))
* **store:** the index and its backup copy are 0600 whatever the data directory's mode (index-private) ([55fdeed](https://github.com/nicolaspearson/claude-ephant/commit/55fdeeda19b86b278b00af5cc28c72ab1ad745de))
* **sync:** one bad file stops no sync; it is skipped, named and counted until a sync skips none (sync-robust) ([a60dd9b](https://github.com/nicolaspearson/claude-ephant/commit/a60dd9b5613802f4a510c347a87e873f82878fa8))
* **ticket:** corpus --clean removes only what its manifest lists, and tracker detection reads the remote's host and never prints its credentials (ticket-clean, remote-secrets) ([0b691f4](https://github.com/nicolaspearson/claude-ephant/commit/0b691f48f2d96a7903e19d88124474208370d12d))

## [0.13.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.12.0...v0.13.0) (2026-11-02)


### Features

* **cli:** freeze the 1.0 CLI: help for every command, checkpoint stats --since, notes dropped from the checkpoint log (cli-freeze) ([5e89a28](https://github.com/nicolaspearson/claude-ephant/commit/5e89a284372dde14e352a03a61bc88a8d57bbd20))
* **datadir:** checkpoint log and ticket-audit ledger move into the data directory (logs-into-data-dir) ([cbf81a5](https://github.com/nicolaspearson/claude-ephant/commit/cbf81a596d39e8fefaa7404334bcd9d9e94988ac))
* **datadir:** Linux keeps its data under XDG_DATA_HOME, moving the old directory once (linux-data-dir) ([abc8047](https://github.com/nicolaspearson/claude-ephant/commit/abc80479a7fa334c640b4170627891230bf27fe5))
* **lint:** skill lint under task check; docs: commands.md against --help, review marked experimental (skill-lint, review-status, cli-docs) ([88720d7](https://github.com/nicolaspearson/claude-ephant/commit/88720d77030cdb761835082d22ccf58748d9b2d2))
* **release:** publish a draft release by hand through workflow_dispatch (release-dispatch) ([4d8c42f](https://github.com/nicolaspearson/claude-ephant/commit/4d8c42fed9eaad5499ce6c7f2f96ea00705b2dea))
* **review:** a run logged again after a later finding replaces its earlier line, counted once; mr-review ticks and new actions (review-log-followup) ([b6c7bf0](https://github.com/nicolaspearson/claude-ephant/commit/b6c7bf06ef83209e9ecbcd7d11401e9bd6b333fc))
* **review:** log each published finding's anchor and the forge's answer; stats count them by forge and kind (review-anchor-log) ([5ffd6bf](https://github.com/nicolaspearson/claude-ephant/commit/5ffd6bf5d2bd59d0fea6452227b1096d81f31ccc))


### Bug Fixes

* **mine:** ele mine --report keeps the mined notes counts as the Stop hook's baseline (cli-freeze) ([9e05ba9](https://github.com/nicolaspearson/claude-ephant/commit/9e05ba9f61eed5a457bc0aa2f2c6eebcb4e25d7f))
* **recipe:** a name a script's loaded folder does not quote is not checked, never a finding, even beside a table of its other names (recipe-script-rule) ([0267fc0](https://github.com/nicolaspearson/claude-ephant/commit/0267fc088f207214a43f6a8cc29a8a2592679afd))
* **transcript:** redact before Truncate cuts, so no fragment of a split secret is indexed (redact-before-cut) ([96728a5](https://github.com/nicolaspearson/claude-ephant/commit/96728a52d9e9b564acf92001d337c21e642b4b29))

## [0.12.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.11.0...v0.12.0) (2026-10-29)


### Features

* **checkpoint:** a test is never changed to pass; bugs.md reports one ([ad4eaf5](https://github.com/nicolaspearson/claude-ephant/commit/ad4eaf561046eef2c47e74c55348a5ce5c95235d))
* **checkpoint:** log and stats take review records ([27813ea](https://github.com/nicolaspearson/claude-ephant/commit/27813ea7d42f3474f23dc754f1d31d5393e8a72f))
* **checkpoint:** port the checkpoint hooks and state scripts to ele checkpoint ([33168d0](https://github.com/nicolaspearson/claude-ephant/commit/33168d0f9cb77aa8f9b1bd7e59051cec53b24f1c))
* **config:** auto_note_writes writes proposed notes without asking; task install builds into the release slot ([a90c3c0](https://github.com/nicolaspearson/claude-ephant/commit/a90c3c0906d4264867b86dfcc66a659b8d3ee144))
* **config:** colour option turns off the start block's and Stop hook's highlighting ([8da515c](https://github.com/nicolaspearson/claude-ephant/commit/8da515c0cc45947af3d5c15349adc68d55ce6eec))
* **config:** notes_ask and compact_hint_at options, the Stop hook's notes ask and size hint switched through config ([ed21d31](https://github.com/nicolaspearson/claude-ephant/commit/ed21d31f98fe4839031a24165190792abd27c735))
* **config:** review_voice, a path option settable per owner ([5e2524f](https://github.com/nicolaspearson/claude-ephant/commit/5e2524f7a0a3a35d9a252e703c0f53db82e91097))
* **flag:** ele flag good|bad and /ele:flag stamp a session moment, listed by ele flag list (session-flags) ([6e001c2](https://github.com/nicolaspearson/claude-ephant/commit/6e001c2f235afe8547b26660ba6e051fe089440b))
* **handoff:** a handoff's first line points at the next plan item or issue URL; wrap skips it only with one active plan and no ticket ([f809502](https://github.com/nicolaspearson/claude-ephant/commit/f809502eef65f0659a7fad848334bdea6775f7af))
* **handoff:** lone_handoff_pending option and /ele:handoff list (handoff-picking) ([d33b749](https://github.com/nicolaspearson/claude-ephant/commit/d33b7490ca1e49522e270945c339eb803c1213c9))
* **handoff:** lone_handoff_pending option and /ele:handoff list (handoff-picking) ([a2a9507](https://github.com/nicolaspearson/claude-ephant/commit/a2a95074f9ed8ffc58d720ab61608e1e908b7882))
* **handoff:** mark guesses, durable paths only, name plan items, take a focus argument ([cc59379](https://github.com/nicolaspearson/claude-ephant/commit/cc59379bbabe5e984145c928d2e8c84ff16ea265))
* **index:** notes-ask hook blocks carry the work before them and whether a note followed ([d568535](https://github.com/nicolaspearson/claude-ephant/commit/d5685352f8a6a7aff22c56d3fe0270a49f1b4057))
* **notes:** an everywhere scope, a note saved once for every owner and every session ([63ff283](https://github.com/nicolaspearson/claude-ephant/commit/63ff283241d82765a9d2a9ec08defce8464a9c39))
* **plan:** /ele:plan new and convert ground their rounds and run a 2-to-3-pass audit and review loop before start (review-loop) ([8ad0016](https://github.com/nicolaspearson/claude-ephant/commit/8ad0016d47ea872c8970fb7dace7ea138cbf7523))
* **plan:** /ele:plan-audit close sorts a closing plan's Decisions into ADR, spec or plan by the three-part test, every closing action naming it (decision-fold) ([59be954](https://github.com/nicolaspearson/claude-ephant/commit/59be95466e8bbac6faec360a646896c236472293))
* **plan:** ele plan check and lint-docs flag ele data in plans; the repository's plans describe what was observed instead ([00d2bee](https://github.com/nicolaspearson/claude-ephant/commit/00d2bee9e366ba9f5e42e8fc517f58114e452c4b))
* **plan:** ele plan check warns on an open unnamed action and on a closing action ticked with others open (unnamed-action-warning) ([8b98642](https://github.com/nicolaspearson/claude-ephant/commit/8b9864234bb71e2612a9103561e301633abf2647))
* **plan:** ele plan start names the plans it could not check for a name clash, and ele plan done stores a closed plan's missing record (start-clash-unchecked); tick new-eval ([fbe9256](https://github.com/nicolaspearson/claude-ephant/commit/fbe92560ded38c8280ed94aec8d71b613e2455c0))
* **plan:** ele:plan-reviewer reviews a draft plan against its requirements, spec, conventions and accepted ADRs (plan-reviewer) ([77cf68d](https://github.com/nicolaspearson/claude-ephant/commit/77cf68daeba0d47d5482fedee8c5800e0f94d0c6))
* **plan:** plan-audit's Drafts mode audits unstarted drafts beside every active plan, reporting severities and asking nothing (drafts-mode) ([3838cd4](https://github.com/nicolaspearson/claude-ephant/commit/3838cd45fa641126d19b79372630f570615f9051))
* **plan:** the ticket corpus keys an Inbox item on its title, naming only an action (ticket-inbox-names) ([a1a2803](https://github.com/nicolaspearson/claude-ephant/commit/a1a280352e7af32709afe0d438919fe37b28d578))
* **recall:** sync indexes a sent heads up prompt as kind heads-up, a turn start like a prompt (sent-heads-ups) ([7e53104](https://github.com/nicolaspearson/claude-ephant/commit/7e5310431bd838b0f71a2d07383bc1896ac11fe7))
* **recipe:** ele:recipe audit checks the user's skills for stale commands, flags and versions ([493f088](https://github.com/nicolaspearson/claude-ephant/commit/493f088c21b384ab80840841bd93aeaccf00c2fe))
* **recipe:** ele:recipe keeps a procedure as a skill in every profile, offered by ele:wrap behind the recipes option ([082ef71](https://github.com/nicolaspearson/claude-ephant/commit/082ef716e08edbbc4c222b8daa2fd3cde5dfd585))
* **recipe:** recipe_dir option writes a recipe once and links each profile (recipe-dir) ([d7cde07](https://github.com/nicolaspearson/claude-ephant/commit/d7cde07859d0124101fadd4bfb78d9ed11da4a90))
* **remember:** Propose asks four Write/Skip questions per call and as many calls as it takes; a remember-many eval proposes five ([5e54c79](https://github.com/nicolaspearson/claude-ephant/commit/5e54c7962096e159d017c9c9ba5bf43f4d6f91d0))
* **reminder:** --every takes minutes, hours or days and --due a time ([4f7a8c9](https://github.com/nicolaspearson/claude-ephant/commit/4f7a8c9a0c34c6bd8099825ee09548cc1a0bc976))
* **reminders:** dated reminders shown at session start from their due date until closed ([fb12e2f](https://github.com/nicolaspearson/claude-ephant/commit/fb12e2faea48710b7d3ff3e9faf67700019dff6c))
* **reminders:** ele reminder list --colour highlights as the start block does; the plain list drops control characters ([c1be2e1](https://github.com/nicolaspearson/claude-ephant/commit/c1be2e1f67ea3b35a412b0c278d9107fba8895aa))
* **reminders:** nudges come back N days after each close, or after a done file changes ([0cc19d4](https://github.com/nicolaspearson/claude-ephant/commit/0cc19d4eae0bd82f1b2bd71c316eed98f9283f55))
* **reminders:** start block's reminders header bold, due date yellow, a nudge's ↻ and interval magenta ([4d4f8d7](https://github.com/nicolaspearson/claude-ephant/commit/4d4f8d789776bd4d72267c1ac96327cd61df46ba))
* **review:** ele:review skill, its reader agent and docs ([6639315](https://github.com/nicolaspearson/claude-ephant/commit/6639315e464e9d47cf45678d7f5a505d1f4b2ade))
* **review:** second list, fixed Raw Markdown shape, merge state and follow-ups from a first real review ([b859135](https://github.com/nicolaspearson/claude-ephant/commit/b8591350b78a64fcaf0b5470b2a71f1261258836))
* **session-start:** keep the start block under Claude Code's hook output cap, cutting oldest questions past it ([50db5c9](https://github.com/nicolaspearson/claude-ephant/commit/50db5c948e7c959e76cd4861ff858d3c9db4b14e))
* **setup:** /ele:setup maps an unowned directory through ele owner, named by the start block (onboarding) ([446ded4](https://github.com/nicolaspearson/claude-ephant/commit/446ded49d3daa80655030d957e3a046f32085ba4))
* **stopcheck:** replay the notes ask over archived stops ([dd54e24](https://github.com/nicolaspearson/claude-ephant/commit/dd54e24630b3c79ab2f0564b9dd3a824cfb9e596))
* **wrap:** add ele:wrap, a session wrap-up that asks before recording ([0d2ff6f](https://github.com/nicolaspearson/claude-ephant/commit/0d2ff6f09cc933449b188b47d8c9d0a011de59a1))


### Bug Fixes

* **backup:** copy plans/ so a restore keeps closed plans' item names (backup-plans) ([ae52352](https://github.com/nicolaspearson/claude-ephant/commit/ae5235296170b04c874ed9bb6d59b929c5072254))
* **checkpoint:** the orphan commit in TestBaseTakesTheUpstreamElseOriginsDefaultBranch sets its own git identity, so CI passes ([63c6b75](https://github.com/nicolaspearson/claude-ephant/commit/63c6b7587f30779dd5138a7a9f80333cdf79ca64))
* **index:** hook-block checkpointed counts a hand-run checkpoint; reply skips a notes-ask answer at the same Stop ([9c1903a](https://github.com/nicolaspearson/claude-ephant/commit/9c1903aba2e1a0d23ed1fadb146b9e0cab7be257))
* **plan:** plan check warns only on ele data ele resolves; ele show finds a prefix by range (plan-check-ids) ([d37da00](https://github.com/nicolaspearson/claude-ephant/commit/d37da00d589864c7bdb2adf2bf0dd31280e62a1c))
* **plan:** stored plans are renamed into place so a backup never copies a torn one (plan-write-atomic) ([42a5829](https://github.com/nicolaspearson/claude-ephant/commit/42a5829f120e3715bfa83f2f09c83a999bc95ea9))
* **recipe:** always write a recipe to the running profile, whatever it holds ([cccc246](https://github.com/nicolaspearson/claude-ephant/commit/cccc246a8c6d2bf7799c9bcf70ee59efbbff8b74))
* **recipe:** audit leaves man-page flags, package runners and delegating scripts out of findings ([6aa7ac9](https://github.com/nicolaspearson/claude-ephant/commit/6aa7ac99f9e9e767c13a18ca5ae19d186207e7a7))
* **recipe:** audit reads man pages in the C locale so flags keep ASCII hyphens (man-hyphens) ([282883d](https://github.com/nicolaspearson/claude-ephant/commit/282883d6d040ba081c7e9b845dc0c7c42e848ba7))
* **recipe:** no-run-step grader catches the command shapes no-run-script does (no-run-step-shapes) ([06b6009](https://github.com/nicolaspearson/claude-ephant/commit/06b60091825414673e278137aa802b9de71c4f81))
* **recipe:** report says when recipe_dir is unset and how to set it ([4cd535b](https://github.com/nicolaspearson/claude-ephant/commit/4cd535b001bf5f0b2370d0adf0f9adb27673cb7c))
* **recipe:** skill runs man in the C locale (man-hyphens) ([700c8ed](https://github.com/nicolaspearson/claude-ephant/commit/700c8edca5360bd8e9b67277298eeaaa0e5070b4))
* **review:** split the walk-through into summary, findings, second list and merge state, each with a done-when ([c6da191](https://github.com/nicolaspearson/claude-ephant/commit/c6da1911fdc4dc18a78ed6472db28ee4fd833745))
* **review:** steps 8 to 12 print by pausing, each print the turn's closing reply ([7199de1](https://github.com/nicolaspearson/claude-ephant/commit/7199de1f50139e03a683c014041c971526418912))
* **review:** the second list joins the last findings call when it has room; reword review-skill's pending-review done-when ([014bd63](https://github.com/nicolaspearson/claude-ephant/commit/014bd63b22e40e35b1c81131fecf6f7bb72107cf))
* **review:** the walk-through shows everything in questions; second-list findings get a table; a pending review is read up front ([dd06277](https://github.com/nicolaspearson/claude-ephant/commit/dd062779191900eb801906e92b5ca4a5e5338db9))
* **review:** with a pending review held, the publish question offers Check again instead of Publish ([8d7c596](https://github.com/nicolaspearson/claude-ephant/commit/8d7c59606ea7f97fa350acc57034b16adcb71af0))
* **stop-check:** a proposal's own calls, cd-prefixed ele remember and read-only Bash stop asking for notes ([e8be496](https://github.com/nicolaspearson/claude-ephant/commit/e8be4964af093a08d84fbc30587bb6464ad5a750))
* **stop-check:** a quoted heredoc in a note's body is a read, a read after a note marks mid-task; TestAdvance sorted ([7f042de](https://github.com/nicolaspearson/claude-ephant/commit/7f042de8e14df4077362c083c78c4ebd346e00e2))
* **stop-check:** a read in a note's substitution marks mid-task; quoted ) and &lt;&lt; inside $( ) no longer end it ([d170ef9](https://github.com/nicolaspearson/claude-ephant/commit/d170ef9451ad27ad5f22d47734a5001bd0035c8d))
* **stop-check:** a recipe run keeps earlier work pending for the notes ask ([055a8c0](https://github.com/nicolaspearson/claude-ephant/commit/055a8c0372bf3fa6b363b3dfda7375e792b90b99))
* **stop-check:** a write chained after ele remember is still work; eval graders read past escaped quotes and newlines ([7897e10](https://github.com/nicolaspearson/claude-ephant/commit/7897e10048a441eeded71acaa586ae13d62eed9c))
* **stop-check:** no notes ask during a review, from its readers' launch to its log line ([775f7ae](https://github.com/nicolaspearson/claude-ephant/commit/775f7ae0f9ec37a2968c2955715943ca358504b6))
* **stopcheck:** a notes proposal clears a subagent's earlier edit ([8427cbb](https://github.com/nicolaspearson/claude-ephant/commit/8427cbbc4a63cd66328ef296c6a57de61082f380))
* **stopcheck:** an ele remember --help lookup is a read, not a note ([7a9e304](https://github.com/nicolaspearson/claude-ephant/commit/7a9e3048e1788a31150d13d3f2780ebbed822b5c))
* **test:** rename shadowed variables in the everywhere-note session-start test ([40080b6](https://github.com/nicolaspearson/claude-ephant/commit/40080b65da00ce9cad5851188130765572017ef2))
* **wrap:** end line names deferred and skipped work; wrap evals get their own repository ([8e7f9ef](https://github.com/nicolaspearson/claude-ephant/commit/8e7f9ef3fcd8094a69b7a0640f4465f19b2657d8))
* **wrap:** propose a handoff unless the start block covers the next step; write it after the rest are answered ([19e931b](https://github.com/nicolaspearson/claude-ephant/commit/19e931bb7bf37b784c1a8bf6ca21b0cbfac3afae))

## [0.11.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.10.0...v0.11.0) (2026-10-22)


### ⚠ BREAKING CHANGES

* **config:** ele config file with per-owner overrides; checkpoint_gate moves off userConfig

### Features

* **config:** ele config file with per-owner overrides; checkpoint_gate moves off userConfig ([bfc4872](https://github.com/nicolaspearson/claude-ephant/commit/bfc487297e9ca903eb2578d6a7a584708a07d9cf))
* **events:** follow each checkpoint block to its paths, reply and checkpoint; add ele show --at ([6edaa43](https://github.com/nicolaspearson/claude-ephant/commit/6edaa4379a32cd3d8679fcf249d4f8bb4e635472))


### Bug Fixes

* **events:** count n't a checkpoint as a dispute ([d3a017c](https://github.com/nicolaspearson/claude-ephant/commit/d3a017c3a2235631088608e8c44de20be4f399a0))
* **mine:** cut units at exact checkpoint names and the turn that records ([bc27b81](https://github.com/nicolaspearson/claude-ephant/commit/bc27b81cea99192bda69c052390331493dd48b0f))
* **mine:** open a checkpoint run on its call when another line shares its time ([c34957a](https://github.com/nicolaspearson/claude-ephant/commit/c34957a4dc38b275c318e15df50380b094b7ee01))
* **mine:** read a compaction summary as no human message ([49e1501](https://github.com/nicolaspearson/claude-ephant/commit/49e1501f533cacf845cb6e741e6478f4d8d09b0e))

## [0.10.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.9.0...v0.10.0) (2026-10-22)


### Features

* **remember:** --supersedes repeats so one note replaces several ([5157085](https://github.com/nicolaspearson/claude-ephant/commit/5157085829866a7fe321dd9731eb8cae98d124a6))


### Bug Fixes

* **plan:** check as-of dates in headings ([09246b6](https://github.com/nicolaspearson/claude-ephant/commit/09246b6bccdb83acfb8c1f15027825406d4aa6df))
* **plan:** resolve a root-relative plan path from a subdirectory ([b869c68](https://github.com/nicolaspearson/claude-ephant/commit/b869c68dc57c9d8cbda8b66ba602ef928c7c03fa))

## [0.9.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.8.0...v0.9.0) (2026-10-22)


### Features

* **eval:** recall smoke case and task eval ([d5a7faa](https://github.com/nicolaspearson/claude-ephant/commit/d5a7faa36836f3902d4494d29e1393fc43191c15))

## [0.8.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.7.0...v0.8.0) (2026-10-22)


### Features

* **mine:** ele mine --report, figures from the last stored judgment per unit ([d4db6d6](https://github.com/nicolaspearson/claude-ephant/commit/d4db6d648e716769adb3d0cad178f940fe99d050))
* **mine:** time each judged unit's window from its transcript; report-figures done ([76fea73](https://github.com/nicolaspearson/claude-ephant/commit/76fea732d54de2e7757e078bbe9e20e8ee063a9d))


### Bug Fixes

* **checkpoint:** tick line names the item, not its position; light-checkpoint ticked ([5da5497](https://github.com/nicolaspearson/claude-ephant/commit/5da5497caefe9813ef7013dec0b4b5ea0beac1dd))

## [0.7.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.6.0...v0.7.0) (2026-10-22)


### Features

* **plan-audit:** ele:plan-audit over every active plan; ticket corpus takes --plan repeated ([c70693d](https://github.com/nicolaspearson/claude-ephant/commit/c70693df9c60a11a093f9051b77f0cb9d6a7a41a))

## [0.6.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.5.0...v0.6.0) (2026-10-21)


### Features

* **checkpoint:** shape check in conventions; plan step before re-review, ele plan check in the gate ([a2d9787](https://github.com/nicolaspearson/claude-ephant/commit/a2d978767131b4d3269091fec753f03984d69a0d))
* **plan:** ele plan check lists stale blockers, dates, claims, inbox items and readiness to close ([b073aba](https://github.com/nicolaspearson/claude-ephant/commit/b073aba813e3cb0d3103a6441c414d5179442cdb))

## [0.5.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.4.0...v0.5.0) (2026-10-21)


### Features

* **plan:** blocked: edges by item name, after: dates, closed-plan store ([630f5a0](https://github.com/nicolaspearson/claude-ephant/commit/630f5a04008afd344d8b89460051b22f5b5e2d56))
* **plan:** items lead with a kebab name; ledger keys on it ([2e04e2a](https://github.com/nicolaspearson/claude-ephant/commit/2e04e2a1caf745b6a265d9936008ea1447df975b))

## [0.4.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.3.0...v0.4.0) (2026-10-21)


### Features

* **events:** --during &lt;skill&gt; keeps a run's events ([29412de](https://github.com/nicolaspearson/claude-ephant/commit/29412def687070473485626e1549dd4510a3465a))
* **events:** keep a tool error's tail; error tables classed from it ([1f21437](https://github.com/nicolaspearson/claude-ephant/commit/1f21437d3a81ffe8639204027e2ccb9732035b98))
* **install:** Homebrew tap and install.sh, checked after each release ([53f8c96](https://github.com/nicolaspearson/claude-ephant/commit/53f8c96990456d13bce6b9d42c095a99ef17f71a))

## [0.3.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.2.0...v0.3.0) (2026-10-21)


### Features

* ele version and task upgrade, checked against the latest release ([da7243f](https://github.com/nicolaspearson/claude-ephant/commit/da7243f42f60bb257e7139b34f8f81a5cfeda743))

## [0.2.0](https://github.com/nicolaspearson/claude-ephant/compare/v0.1.1...v0.2.0) (2026-10-21)


### Features

* **checkpoint:** spec reviewer for plan items and tickets ([ffecf6f](https://github.com/nicolaspearson/claude-ephant/commit/ffecf6f944e8665e950e6e8e48f7b3d49a9ec23f))
* **events:** tool-error events, and index entries by source ([4fafa3b](https://github.com/nicolaspearson/claude-ephant/commit/4fafa3b17999fd99f06269e4e2edabd01e06af2f))

## [0.1.1](https://github.com/nicolaspearson/claude-ephant/compare/v0.1.0...v0.1.1) (2026-10-21)


### Miscellaneous Chores

* release 0.1.1 ([d48fd6f](https://github.com/nicolaspearson/claude-ephant/commit/d48fd6f9335cf91ca2c60bf2d75cba2354b6f535))
