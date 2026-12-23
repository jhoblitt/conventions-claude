## [1.14.1](https://github.com/jhoblitt/conventions-claude/compare/v1.14.0...v1.14.1) (2026-12-23)

### Bug Fixes

* **go-conventions:** print what fmt-check and fix-check found ([6216679](https://github.com/jhoblitt/conventions-claude/commit/621667952037ec1b0c6b4a6889b1b499ea16178a))

### Documentation

* **go-conventions:** correct what go fix -diff exits with ([46eef02](https://github.com/jhoblitt/conventions-claude/commit/46eef022768e542c32bceece7efc23f5f5dcf914))


## What's Changed
* fix(go-conventions): print what fmt-check and fix-check found by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/74

## [1.14.0](https://github.com/jhoblitt/conventions-claude/compare/v1.13.0...v1.14.0) (2026-12-10)

### Features

* **github-conventions:** require and audit the repository's About description ([6e88710](https://github.com/jhoblitt/conventions-claude/commit/6e88710c5b6d93bebdda0abe1aa48ebe8f03fecb))


## What's Changed
* feat(github-conventions): require and audit the repository's About description by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/67

## [1.13.0](https://github.com/jhoblitt/conventions-claude/compare/v1.12.1...v1.13.0) (2026-12-10)

### Features

* **code-conventions:** link advisories, commits, and worded PR mentions ([ada210a](https://github.com/jhoblitt/conventions-claude/commit/ada210a47d3f9f59094a2eaafa524fc4634b92d6)), closes [#N](https://github.com/jhoblitt/conventions-claude/issues/N) [#N](https://github.com/jhoblitt/conventions-claude/issues/N)


## What's Changed
* feat(code-conventions): link advisories, commits, and worded PR mentions by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/66

## [1.12.1](https://github.com/jhoblitt/conventions-claude/compare/v1.12.0...v1.12.1) (2026-12-07)

### Bug Fixes

* build the plugins' Go launchers with GOWORK=off ([fad1ae2](https://github.com/jhoblitt/conventions-claude/commit/fad1ae288c7fcc5da564a792e36eccfebbd58910)), closes [jhoblitt/rook-claude#183](https://github.com/jhoblitt/rook-claude/issues/183)


## What's Changed
* fix: build the plugins' Go launchers with GOWORK=off by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/65

## [1.12.0](https://github.com/jhoblitt/conventions-claude/compare/v1.11.1...v1.12.0) (2026-12-07)

### Features

* **github-conventions:** open the PR for requested work without asking ([b23ae63](https://github.com/jhoblitt/conventions-claude/commit/b23ae63b189c173560137de4c220c4908f905f6a))


## What's Changed
* feat(github-conventions): open the PR for requested work without asking by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/64

## [1.11.1](https://github.com/jhoblitt/conventions-claude/compare/v1.11.0...v1.11.1) (2026-12-01)

### Bug Fixes

* resolve a tool launcher's plugin root from its own location ([dd332f2](https://github.com/jhoblitt/conventions-claude/commit/dd332f2b36ecf8534179eb5a8c81de8853757c16))


## What's Changed
* fix: resolve a tool launcher's plugin root from its own location by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/61

### Resolved issues

* [#59](https://github.com/jhoblitt/conventions-claude/issues/59) github-conventions, go-conventions: tools/run.sh exits 127 with "CLAUDE_PLUGIN_ROOT is unset" when run as the skills invoke it

## [1.11.0](https://github.com/jhoblitt/conventions-claude/compare/v1.10.0...v1.11.0) (2026-11-30)

### Features

* **github-conventions:** rebase onto the base branch before a push to a PR ([1a14292](https://github.com/jhoblitt/conventions-claude/commit/1a14292a260b88080d9eb5b1dffe2e5b9c45a11c))


## What's Changed
* chore(deps): bump the github-actions group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/54
* chore(deps): bump the go-dependencies group across 2 directories with 3 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/57
* feat(github-conventions): rebase onto the base branch before a push to a PR by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/58

### Resolved issues

* [#55](https://github.com/jhoblitt/conventions-claude/issues/55) github-conventions: a push that opens or updates a PR is not rebased onto the base branch's current head

## [1.10.0](https://github.com/jhoblitt/conventions-claude/compare/v1.9.0...v1.10.0) (2026-11-30)

### Features

* **code-conventions:** add a Stop hook that checks a reply for bare mentions ([8b03a6f](https://github.com/jhoblitt/conventions-claude/commit/8b03a6f6a8950964d70da83468bfedd0c3610db8)), closes [#N](https://github.com/jhoblitt/conventions-claude/issues/N)

### Documentation

* state once that a hook binary fails open ([2af3908](https://github.com/jhoblitt/conventions-claude/commit/2af3908dac8d64fccd23aa3918fb209e46eff0e3))


## What's Changed
* feat(code-conventions): add a Stop hook that checks a reply for bare mentions by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/56

## [1.9.0](https://github.com/jhoblitt/conventions-claude/compare/v1.8.4...v1.9.0) (2026-11-02)

### Features

* **github-conventions:** key a callable workflow's concurrency on its own name ([3853949](https://github.com/jhoblitt/conventions-claude/commit/385394967b0794f231665bd5cb79fa259532ebfe))
* **go-conventions:** allow a go1.27 toolchain line for checkout builds ([d5c3c1b](https://github.com/jhoblitt/conventions-claude/commit/d5c3c1b230885f6c4f618c22c678353d2faa670f))
* **go-conventions:** support a repository that publishes no binaries ([1544d0e](https://github.com/jhoblitt/conventions-claude/commit/1544d0efb5b81957f52d375cdabb6e5c624608fb))

### Bug Fixes

* **github-conventions:** install actionlint v1.7.12 in workflow-lint ([9964738](https://github.com/jhoblitt/conventions-claude/commit/99647385d61f809979babfef60e82afb478552dc))
* **github-conventions:** match breaking-change footers in any case ([8d995aa](https://github.com/jhoblitt/conventions-claude/commit/8d995aab648001463f885abd138e7288be201e1d))
* **go-conventions:** run an exact goreleaser release in the release workflow ([64586e3](https://github.com/jhoblitt/conventions-claude/commit/64586e378bca3bc8600764e2f9e61e0bc75706cf))
* **go-conventions:** stop govulncheck-action checking out with credentials ([55c7cc2](https://github.com/jhoblitt/conventions-claude/commit/55c7cc208a5c4e34c0e91ae2f8e3d4777ab199a0))


## What's Changed
* chore(deps): bump the go-dependencies group across 2 directories with 2 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/36
* chore(deps): bump the github-actions group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/37
* fix: six convention gaps found in downstream repositories by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/45

### Resolved issues

* [#39](https://github.com/jhoblitt/conventions-claude/issues/39) github-conventions: breaking-footer passes breaking-change lines semantic-release matches case-insensitively
* [#40](https://github.com/jhoblitt/conventions-claude/issues/40) go-conventions: release template floats goreleaser on ~> v2 in a job holding write and OIDC tokens
* [#41](https://github.com/jhoblitt/conventions-claude/issues/41) github-conventions: workflow-lint template pins actionlint v1.7.7, which rejects runs.using: node24
* [#42](https://github.com/jhoblitt/conventions-claude/issues/42) go-conventions: ci template's govulncheck step re-checks out the repository with persisted credentials
* [#43](https://github.com/jhoblitt/conventions-claude/issues/43) go-conventions: support a Go repository that releases with semantic-release and publishes no binaries
* [#44](https://github.com/jhoblitt/conventions-claude/issues/44) go-conventions: a minor-only go 1.27 directive makes GOTOOLCHAIN=auto builds use go1.27.0

## [1.8.4](https://github.com/jhoblitt/conventions-claude/compare/v1.8.3...v1.8.4) (2026-10-20)

### Bug Fixes

* **github-conventions:** prove a rebase with range-diff and push it unasked ([32d7875](https://github.com/jhoblitt/conventions-claude/commit/32d78753e567bac0c55e179d390322144cf35f84))


## What's Changed
* fix(github-conventions): prove a rebase with range-diff and push it unasked by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/38

## [1.8.3](https://github.com/jhoblitt/conventions-claude/compare/v1.8.2...v1.8.3) (2026-10-12)

### Bug Fixes

* **ceph-conventions:** state Ceph's commit title and AI-assistance rules ([039e01c](https://github.com/jhoblitt/conventions-claude/commit/039e01c822c80ee0cc363c375c30d0599e7e3482)), closes [ceph/ceph#66788](https://github.com/ceph/ceph/issues/66788)


## What's Changed
* fix(ceph-conventions): state Ceph's commit title and AI-assistance rules by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/35

## [1.8.2](https://github.com/jhoblitt/conventions-claude/compare/v1.8.1...v1.8.2) (2026-10-09)

### Bug Fixes

* **github-conventions:** carry scorecard-action's release tag in its template ([2c20674](https://github.com/jhoblitt/conventions-claude/commit/2c20674c4df696dd058d5f5848a7f259129dfb4f))


## What's Changed
* fix(github-conventions): carry scorecard-action's release tag in its template by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/33

## [1.8.1](https://github.com/jhoblitt/conventions-claude/compare/v1.8.0...v1.8.1) (2026-10-09)

### Bug Fixes

* **go-conventions:** pin golangci-lint v2.14.0 ([573844e](https://github.com/jhoblitt/conventions-claude/commit/573844e52a53e8d2cfd2723d6765d501d82c9928))


## What's Changed
* fix(go-conventions): pin golangci-lint v2.14.0 by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/34

## [1.8.0](https://github.com/jhoblitt/conventions-claude/compare/v1.7.0...v1.8.0) (2026-10-07)

### Features

* **ceph-conventions:** add the Ceph contribution canon ([8f06b36](https://github.com/jhoblitt/conventions-claude/commit/8f06b3649259a2ec6ba0c9e87153bcba9aab8379))


## What's Changed
* feat(ceph-conventions): add the Ceph contribution canon by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/31

## [1.7.0](https://github.com/jhoblitt/conventions-claude/compare/v1.6.1...v1.7.0) (2026-10-07)

### Features

* **code-conventions:** add a security-disclosures reference ([c98ea84](https://github.com/jhoblitt/conventions-claude/commit/c98ea8435d3f75fdca46e63598c21bf4dd54fae2))
* **github-conventions:** add a disclosure-gists reference ([2352ac2](https://github.com/jhoblitt/conventions-claude/commit/2352ac2cee860803d3dd9d87580573237c63aa77))


## What's Changed
* feat: record the security-disclosure package and its gist delivery by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/32

## [1.6.1](https://github.com/jhoblitt/conventions-claude/compare/v1.6.0...v1.6.1) (2026-10-07)

### Bug Fixes

* **github-conventions:** scan the merge and squash messages GitHub renders ([e12c942](https://github.com/jhoblitt/conventions-claude/commit/e12c942527c57c439b01dbd07029ea0c7d9aec02))


## What's Changed
* fix(github-conventions): scan the merge and squash messages GitHub renders by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/30

## [1.6.0](https://github.com/jhoblitt/conventions-claude/compare/v1.5.1...v1.6.0) (2026-10-02)

### Features

* **code-conventions:** link code citations in durable documents to a pinned line range ([883e61a](https://github.com/jhoblitt/conventions-claude/commit/883e61a9a823c6cf389aea53ab9e480e7e9fddb8)), closes [#23](https://github.com/jhoblitt/conventions-claude/issues/23)
* **github-conventions:** keep closing keywords away from references not meant to close ([e65c7ba](https://github.com/jhoblitt/conventions-claude/commit/e65c7ba08c45a4ec8724f635803eeacbb053a911)), closes [owner/repo#N](https://github.com/owner/repo/issues/N) [#N](https://github.com/jhoblitt/conventions-claude/issues/N) [#25](https://github.com/jhoblitt/conventions-claude/issues/25)
* **github-conventions:** link every item a PR description names ([747a237](https://github.com/jhoblitt/conventions-claude/commit/747a2379df434fa602fb070c190e59acf30279c1)), closes [#N](https://github.com/jhoblitt/conventions-claude/issues/N) [#N](https://github.com/jhoblitt/conventions-claude/issues/N) [#24](https://github.com/jhoblitt/conventions-claude/issues/24)

### Documentation

* record the linux-only release targets and the image opt-in ([7f122b3](https://github.com/jhoblitt/conventions-claude/commit/7f122b348939a681b7678ede3e6aba3a31b676d0)), closes [#13](https://github.com/jhoblitt/conventions-claude/issues/13)


## What's Changed
* chore(deps): bump the go-dependencies group across 2 directories with 1 update by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/28
* chore(deps): bump the github-actions group with 3 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/29
* Prose rules: closing keywords, linked references, code citations, release record by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/26

## [1.5.1](https://github.com/jhoblitt/conventions-claude/compare/v1.5.0...v1.5.1) (2026-10-01)

### Bug Fixes

* **go-conventions:** derive the release fork guard from origin ([05f2e94](https://github.com/jhoblitt/conventions-claude/commit/05f2e94bb63fa11fc1f8f1339059d477fb5f538f)), closes [#14](https://github.com/jhoblitt/conventions-claude/issues/14)


## What's Changed
* fix(go-conventions): derive the release fork guard from origin by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/27

### Resolved issues

* [#14](https://github.com/jhoblitt/conventions-claude/issues/14) go-conventions: the release fork guard is derived from the module path, not the remote

## [1.5.0](https://github.com/jhoblitt/conventions-claude/compare/v1.4.0...v1.5.0) (2026-09-29)

### Features

* **code-conventions:** search for an existing report before reproducing ([36bcb6e](https://github.com/jhoblitt/conventions-claude/commit/36bcb6eda52f93bcf0d9e11136b7d16c30f10f6e))
* **code-conventions:** send a vulnerability to the project's private channel ([a32e468](https://github.com/jhoblitt/conventions-claude/commit/a32e4688458332a7644d4797a0d2d529085b16a9))
* **code-conventions:** write a reproducer in the upstream project's language ([4f3b430](https://github.com/jhoblitt/conventions-claude/commit/4f3b43011c19df0565f0f0a163e314bbdb6decd7))
* **github-conventions:** filing an issue waits for an instruction ([293adec](https://github.com/jhoblitt/conventions-claude/commit/293adecf0cd00361b7627300974de12c255a457b))
* **github-conventions:** rank the harness's defaults below every rung ([c2a4cf7](https://github.com/jhoblitt/conventions-claude/commit/c2a4cf750a4f1139f536f6f6af427e71cd81e709))

### Documentation

* state each procedural skill's approval gate in the README ([7955b14](https://github.com/jhoblitt/conventions-claude/commit/7955b14a9e7dbd124fa6c5e13a105c421e54255e))


## What's Changed
* Gate issue filing, private vulnerability reports, prior-art search, upstream-language reproducers by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/22

## [1.4.0](https://github.com/jhoblitt/conventions-claude/compare/v1.3.0...v1.4.0) (2026-09-29)

### Features

* **code-conventions:** bug reports carry a reproducer run before filing ([bdf43c8](https://github.com/jhoblitt/conventions-claude/commit/bdf43c8e1a3373081161533cfc51519e7ec8e20d)), closes [#20](https://github.com/jhoblitt/conventions-claude/issues/20)
* **github-conventions:** keep session links out of commits and PRs, the footer out of PRs ([6dbe865](https://github.com/jhoblitt/conventions-claude/commit/6dbe8653926b55856e46240350587811d360b31e)), closes [jhoblitt/go-ceph#14](https://github.com/jhoblitt/go-ceph/issues/14) [#18](https://github.com/jhoblitt/conventions-claude/issues/18) [#19](https://github.com/jhoblitt/conventions-claude/issues/19)


## What's Changed
* chore(deps): bump the github-actions group with 3 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/16
* chore(deps): bump the go-dependencies group across 2 directories with 2 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/17
* Keep session links and the Claude Code footer out; bug reports carry a reproducer by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/21

### Resolved issues

* [#18](https://github.com/jhoblitt/conventions-claude/issues/18) github-conventions: PR descriptions carry no claude.ai session link
* [#19](https://github.com/jhoblitt/conventions-claude/issues/19) github-conventions: PR descriptions carry no "Generated with Claude Code" footer
* [#20](https://github.com/jhoblitt/conventions-claude/issues/20) code-conventions: bug reports carry no reproduction instructions

## [1.3.0](https://github.com/jhoblitt/conventions-claude/compare/v1.2.2...v1.3.0) (2026-09-11)

### Features

* **code-conventions:** comments and docs describe the present ([38b9928](https://github.com/jhoblitt/conventions-claude/commit/38b992854000e56292f89c5dc71d012d8bd3b680)), closes [#9](https://github.com/jhoblitt/conventions-claude/issues/9)
* **github-conventions:** delete a merged PR's branch on new repositories ([491aeba](https://github.com/jhoblitt/conventions-claude/commit/491aeba93056ed7fad05de7eeba79f43e0c60aca)), closes [#8](https://github.com/jhoblitt/conventions-claude/issues/8)
* **go-conventions:** build linux only and make the image opt-in ([77580a0](https://github.com/jhoblitt/conventions-claude/commit/77580a073129ee6b9387359cc0266cd0870130b4)), closes [#5](https://github.com/jhoblitt/conventions-claude/issues/5)

### Bug Fixes

* **github-conventions:** let commitlint accept sentence-case subjects ([cf47bb7](https://github.com/jhoblitt/conventions-claude/commit/cf47bb78d95f5a6feea09639c957342bcbe4cdc9)), closes [#6](https://github.com/jhoblitt/conventions-claude/issues/6)


## What's Changed
* Resolve the four open issues: doc tense, Dependabot commitlint, delete-branch-on-merge, linux-only releases with image opt-in by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/12

### Resolved issues

* [#5](https://github.com/jhoblitt/conventions-claude/issues/5) go-conventions: goreleaser template should not build darwin and windows by default
* [#6](https://github.com/jhoblitt/conventions-claude/issues/6) github-conventions: commitlint template rejects Dependabot's sentence-case subjects
* [#8](https://github.com/jhoblitt/conventions-claude/issues/8) github-conventions: new repositories are not set to delete branches on merge
* [#9](https://github.com/jhoblitt/conventions-claude/issues/9) code-conventions: comments and docs describe the present, not the change

## [1.2.2](https://github.com/jhoblitt/conventions-claude/compare/v1.2.1...v1.2.2) (2026-09-11)

### Bug Fixes

* **github-conventions:** bump upload-artifact to v7 in the scorecard template ([2e379b1](https://github.com/jhoblitt/conventions-claude/commit/2e379b13470aa8d8d7f7bf393601fab3f25c70f6))
* **go-conventions:** bump upload-artifact to v7 in the ci template ([dbca972](https://github.com/jhoblitt/conventions-claude/commit/dbca97264979928a947408778fbe39f9415bdc1a))


## What's Changed
* chore(deps): bump the go-dependencies group across 2 directories with 2 updates by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/7
* chore(deps): bump actions/upload-artifact from 4.6.2 to 7.0.1 in the github-actions group across 1 directory by @dependabot[bot] in https://github.com/jhoblitt/conventions-claude/pull/3

## New Contributors
* @dependabot[bot] made their first contribution in https://github.com/jhoblitt/conventions-claude/pull/7

## [1.2.1](https://github.com/jhoblitt/conventions-claude/compare/v1.2.0...v1.2.1) (2026-09-11)

### Documentation

* **marketplace:** name both go-conventions dependencies ([fee4c73](https://github.com/jhoblitt/conventions-claude/commit/fee4c73217eb747398d4827854c51e255ffedc2e))


## What's Changed
* docs(marketplace): name both go-conventions dependencies by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/11

## [1.2.0](https://github.com/jhoblitt/conventions-claude/compare/v1.1.0...v1.2.0) (2026-09-11)

### Features

* **code-conventions:** add the chat-links reference ([7385c80](https://github.com/jhoblitt/conventions-claude/commit/7385c8036de74a8f3a43836fff4f7c2f1d948547))


## What's Changed
* feat(code-conventions): add the chat-links reference by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/10

## [1.1.0](https://github.com/jhoblitt/conventions-claude/compare/v1.0.0...v1.1.0) (2026-09-04)

### Features

* **code-conventions:** add a canon for the language-agnostic rules ([bb067fd](https://github.com/jhoblitt/conventions-claude/commit/bb067fdc27324f23fb487ba6b93f0900168bcbfe))


## What's Changed
* feat: add the code-conventions plugin by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/4

## 1.0.0 (2026-09-04)

### Features

* add the marketplace skeleton ([7001dec](https://github.com/jhoblitt/conventions-claude/commit/7001dec13d0e867b70147c72d9ae88ffaba6ec22))
* **github-conventions:** add the canon skill and references ([320af7b](https://github.com/jhoblitt/conventions-claude/commit/320af7b4146b4907725c458a405060cbe3ebd4a0))
* **github-conventions:** add the converge and new-repo skills ([d569e00](https://github.com/jhoblitt/conventions-claude/commit/d569e008117412694d327e1967c9d0b844dd0e01))
* **github-conventions:** add the ghconv-audit tool ([0a6200d](https://github.com/jhoblitt/conventions-claude/commit/0a6200df501d4cb5bffd542793644119f9061e9c))
* **go-conventions:** add goconv-audit, go-migrator, and go-converge ([0e4f105](https://github.com/jhoblitt/conventions-claude/commit/0e4f105b598d8e3b9900dc35c331852a4d43aec0))
* **go-conventions:** add the canon skill and references ([08db7a3](https://github.com/jhoblitt/conventions-claude/commit/08db7a3bb362ece234d89fa552b2231d7f008590))
* **go-conventions:** add the Go review canon ([90a4084](https://github.com/jhoblitt/conventions-claude/commit/90a4084deb6e9549b2042178eee9196032736e2d))
* **go-conventions:** add the go-new-project scaffold skill ([2df7ca8](https://github.com/jhoblitt/conventions-claude/commit/2df7ca801e87b85c743173f09f550423b2a6a6a6))
* **go-conventions:** add the go-review skill and go-reviewer agent ([6546712](https://github.com/jhoblitt/conventions-claude/commit/65467122f704fd0004892360fca1bb891651a7ac))
* **go-conventions:** add the goconv-hook formatter and session pointer ([8d3f36b](https://github.com/jhoblitt/conventions-claude/commit/8d3f36bb7fc5b75c0364ac460d164e3bc1575ca4))
* **go-conventions:** add the scaffold templates ([167a760](https://github.com/jhoblitt/conventions-claude/commit/167a760127d2c081f194592c608d5487cd28785e))

### Performance Improvements

* **go-conventions:** shorten the agent descriptions ([3428441](https://github.com/jhoblitt/conventions-claude/commit/342844165ddbfa006949bf790decbe48038a69e7))
* **skills:** move the audit contracts behind pointers ([4601a03](https://github.com/jhoblitt/conventions-claude/commit/4601a03c931338f2cd225915ea272575ccf2c138))

### Refactoring

* **github-conventions:** make the breaking-footer check a Go file ([0c22a89](https://github.com/jhoblitt/conventions-claude/commit/0c22a896fcdf64f796f6d1beea2d3af497fc12da))

### Documentation

* describe both plugins in the README ([5739352](https://github.com/jhoblitt/conventions-claude/commit/57393523ba3c8fe15439eadf2630b36e4da184a2))


## What's Changed
* feat: add the go-conventions and github-conventions plugins by @jhoblitt in https://github.com/jhoblitt/conventions-claude/pull/1

## New Contributors
* @jhoblitt made their first contribution in https://github.com/jhoblitt/conventions-claude/pull/1
