# CHANGELOG

## 0.57.0 (2026-12-17)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: count columns in UTF-16 code units, as the protocol does by @mangyau in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/826
* fix: accept a step output reference as a function flag's value by @mangyau in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/813
* feat: complete and hover on a function step's outputs by @mangyau in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/814

## New Contributors
* @mangyau made their first contribution in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/826

**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.56.0...0.57.0

## 0.56.0 (2026-11-24)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* chore: use pnpm for the VS Code dev extension by @parkuman in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/821
* feat: accept auto reruns on function steps (PIE-313) by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/824


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.55.1...0.56.0

## 0.55.1 (2026-11-20)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* docs: move README images off Contentful and overhaul the docs by @parkuman in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/820


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.55.0...0.55.1

## 0.55.0 (2026-11-11)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: accept prefer_same_region on docker images by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/818


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.54.2...0.55.0

## 0.54.2 (2026-11-06)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: only publish a drafted release from its release PR's merge by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/816


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.54.1...0.54.2

## 0.54.1 (2026-10-21)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* refactor: parse templates into a tree of blocks by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/807
* refactor: evaluate templates and conditions as the reference does by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/809
* fix: name matrix jobs as the reference compiler does by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/810


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.54.0...0.54.1

## 0.54.0 (2026-10-21)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* refactor: add the ir package for compiled config by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/797
* chore: add a corpus harness for the compile parse by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/798
* docs: note the anchor cases the parser gets wrong by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/800
* fix: name corpus configs with forward slashes on every platform by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/802
* fix: check the steps under a when in a steps argument by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/803
* test: compare contexts unordered in the corpus parse check by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/804
* feat: complete a declared function's name, and edit what is typed by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/805
* fix: complete Xcode versions in executors, and edit what is typed by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/806


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.53.0...0.54.0

## 0.53.0 (2026-10-21)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: read the flags of a function's default command by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/789
* feat: parse and validate a run step's teardown steps by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/457
* refactor: parse YAML with pure-Go gotreesitter by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/791
* build: drop cgo and Zig from release and CI by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/792
* test: pin AST sizes and benchmark parse allocations by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/793
* refactor: record compile-only facts in a parse side table by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/794
* chore: upgrade go to 1.27.3 by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/795
* ci: revert the windows executor to machine: true by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/796
* fix: merge a sequence of anchors in the order written by @danmux in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/799

## New Contributors
* @danmux made their first contribution in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/791

**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.52.0...0.53.0

## 0.52.0 (2026-10-13)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: show a function's example config on its declaration hover by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/786
* fix: leave pseudo-versions out of function suggestions by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/787


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.51.0...0.52.0

## 0.51.0 (2026-10-06)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: keep commitlint from waiting on a pager by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/775
* refactor: one CircleCI client per session, authenticated per request by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/778
* refactor: remove the unused Config.GetUserId by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/779
* refactor: send the V2 requests through the session's one client by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/780
* feat: show a function flag's type and default when completing it by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/771
* feat: complete a function flag's default value by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/772
* feat: check a numeric function flag gets a number by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/774
* test: let the test helpers take testing.TB by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/777
* feat: hover on a function step's flag by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/776
* test: benchmark the server over LSP by @stiyyagura0901 in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/782

## New Contributors
* @stiyyagura0901 made their first contribution in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/775

**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.50.0...0.51.0

## 0.50.0 (2026-10-05)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: describe resource classes from the resource-classes catalog by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/769


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.49.1...0.50.0

## 0.49.1 (2026-10-02)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* refactor: take a context in the cache, its fetches, and the API clients by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/762
* refactor: pass a context through the parser, validation and services by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/764
* refactor: hand each LSP request's context to the services it calls by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/765
* fix: run requests handled in order under the session's context by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/767
* test: run tests under t.Context() rather than context.Background() by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/766
* fix: stop the CI tools' requests when they are interrupted by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/768


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.49.0...0.49.1

## 0.49.0 (2026-10-01)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: answer go-to-definition with links for clients that read them by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/752
* feat: go to a matrix parameter's declaration from the matrix by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/753
* feat: go from an executor parameter's value to the executor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/754
* fix: cancel a query when the client sends $/cancelRequest by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/756
* feat: rename a job, command or executor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/757
* feat: highlight every mention of what is under the cursor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/758
* feat: link orbs and Docker images to their pages by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/759
* feat: show resolved orb versions and matrix jobs as inlay hints by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/760


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.48.0...0.49.0

## 0.48.0 (2026-09-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: skip the organization lookup when there is no token by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/748
* feat: offer the client's GitHub sign-in for a private orb on GitHub by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/750
* ci: stop the release job hanging on a slow Zig download by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/751


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.47.0...0.48.0

## 0.47.0 (2026-09-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: check setup_remote_docker's Docker version against the catalog by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/744
* feat: answer workspace/symbol with the jobs, commands and more of every config by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/745


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.46.0...0.47.0

## 0.46.0 (2026-09-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* feat: let a client choose how long after a change a document is checked by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/740
* fix: show a job's inline machine executor in the outline by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/741


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.45.4...0.46.0

## 0.45.4 (2026-09-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix(deps): update dependencies, bump golang.org/x/crypto to v0.57.0 by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/738
* test: keep unit tests off the production CircleCI API by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/737


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.45.3...0.45.4

## 0.45.3 (2026-09-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: update resource classes in schema by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/733
* perf: stop reading up the tree for every node when validating by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/735
* fix: only serve documents in a .circleci directory by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/736


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.45.2...0.45.3

## 0.45.2 (2026-09-29)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* test: cover the schema's fixed false errors in acceptance tests by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/728
* test: keep the survey's parameter false errors fixed end to end by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/729
* test: open workflows and steps the survey found wrongly reported by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/730
* test: keep orb and file false errors from the config survey fixed by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/732


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.45.1...0.45.2

## 0.45.1 (2026-09-29)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* test: check typed keys in commands called under conditional steps by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/723
* fix: treat a section's tags as references to its parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/724
* fix: report a built-in step with no body in steps arguments by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/725
* fix: read a plain yes, no, on or off as a boolean by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/727


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.45.0...0.45.1

## 0.45.0 (2026-09-29)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: only offer keys where a key is being written by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/720
* feat: complete as a dot is typed by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/721


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.44.0...0.45.0

## 0.44.0 (2026-09-29)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: word the deploy step's warning as the compiler does by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/711
* fix: warn about a null-body step passed in a steps argument by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/712
* fix: read an executor argument's name in the job it's passed to by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/713
* fix: check a machine's docker_layer_caching given by a parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/715
* fix: check the arguments job groups and the config give typed settings by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/716
* fix: highlight an orb element alias's target in the orb it's declared in by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/717
* fix: describe a job's resource_class and accept deploy as a step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/718
* feat: hover a key to see the schema's description of it by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/719


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.43.2...0.44.0

## 0.43.2 (2026-09-28)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: write a development orb's source to a name Windows accepts by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/692
* fix: forget a config once it is closed by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/694
* perf: remember the project slug of each repository by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/696
* fix: clean up when the client exits or the server is stopped by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/693
* test: cover Docker image checks and completion in the acceptance tier by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/697
* fix: read a Docker Hub namespace again once it is an hour old by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/698
* test: count the acceptance tier's servers in coverage by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/699
* fix: name the newer patch of an orb whose latest is a newer minor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/701
* ci: report coverage, with the acceptance tier's servers counted by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/700
* fix: don't let an inline orb use the config's pipeline parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/702
* fix: check a matrix member's templated requires by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/703
* fix: report job group members and job groups that share a name by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/704
* fix: report a parameter default that isn't of the parameter's type by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/705
* fix: check a parameter used as a typed setting by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/706
* fix: check override-with against the orb job it names by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/707
* fix: report a matrix value used outside its matrix by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/708
* fix: error on a non-string reference as an executor or a matches value by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/709
* fix: report a config with no workflows and no build job by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/710


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.43.1...0.43.2

## 0.43.1 (2026-09-28)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: only warn about the legacy circleci images by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/689
* fix: only hint at a job overriding its executor's settings by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/690


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.43.0...0.43.1

## 0.43.0 (2026-09-28)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: resolve executor aliases by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/673
* fix: resolve command aliases by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/674
* ci: run the release job on an xlarge.gen3 machine by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/677
* fix: warn about a circleci/ image that has credentials by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/676
* fix: publish release-please's draft instead of a second release by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/678
* fix: resolve job aliases by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/675
* fix: name add_ssh_keys steps add_ssh_keys in the outline by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/679
* feat: hover and complete through orb element aliases by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/680
* fix: put each environment variable on its own line in the outline by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/682
* feat: go to definition and references through orb element aliases by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/683
* fix: say which key isn't allowed, and suggest the one meant by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/684
* fix: start each outline section on its key by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/685
* fix: list orb element aliases in the outline by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/687
* fix: find an executor's uses through a job's parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/686
* feat: hover a parameter reference to see its parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/688


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.42.0...0.43.0

## 0.42.0 (2026-09-28)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* chore: move to go-based commitlint by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/632
* ci: run commitlint in the check job by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/637
* ci: publish releases with goreleaser by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/638
* feat: type pipeline values from the expr module's list by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/639
* fix: don't suggest a Linux image for `machine: true` on Windows by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/641
* feat: complete and describe built-in pipeline values by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/640
* fix: look inside commands before hinting to store test results by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/642
* feat: report `<< >>` tags and expressions the compiler can't parse by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/643
* feat: check the parameters used anywhere in an expression by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/644
* fix: drop the stray tabs from the `machine: true` warning by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/645
* fix: give a value that's all one expression the expression's type by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/646
* fix: point a command's Parameters symbol at its parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/647
* feat: check conditions and filters written as expressions by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/648
* fix: list document symbols in the order they appear by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/649
* fix: don't give an undocumented pipeline value as a replacement by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/650
* feat: warn about unknown and replaced pipeline values by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/652
* fix: give every document symbol a kind that fits it by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/651
* test: check the code actions a diagnostic is expected to carry by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/653
* fix: compare positions and range ends correctly by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/654
* fix: select a document symbol's name rather than all of it by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/655
* feat: complete parameters inside an expression by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/656
* fix: report variables a workflow condition or filter doesn't have by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/657
* fix: report a job whose value isn't a map at its name by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/658
* chore: bump expr to v0.1.60 by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/659
* fix: report a name the schema rejects once, at the name by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/660
* fix: say a job with no executor needs one, not that it needs `machine` by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/661
* fix: point a deprecated deploy step at the run step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/662
* fix: don't warn about a workflow named like a job by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/663
* feat: complete bare workflow conditions and filters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/664
* fix: report a parameter value the parser can't read where it's given by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/665
* fix: report a key that is a map or list where it's written by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/667
* feat: warn about an executor no job uses by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/666
* fix: say a parameter is "not defined for" a job, as for a step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/668
* fix: name the empty section rather than saying "Empty assignation" by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/670
* chore: remove test-files by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/671
* fix: report broken YAML once, where go-yaml finds it by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/669
* fix: don't validate ytt templates by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/672


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.41.1...0.42.0

## 0.41.1 (2026-09-27)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: drop document symbols with blank names by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/633
* fix: list runner resource classes by organization, not namespace by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/634


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.41.0...0.41.1

## 0.41.0 (2026-09-26)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
* fix: stop an orb referenced by URL from failing everything it declares by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/514
* fix: don't validate files under .circleci that aren't pipeline config by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/515
* feat: recognise function steps declared in the functions block by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/517
* feat: check function steps against the functions catalog by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/518
* fix(schema): accept a string for paths, keys and fingerprints by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/519
* fix(schema): accept any executor resource class by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/520
* fix(schema): accept an orb at dev:<< pipeline.git.revision >> by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/521
* fix: accept << >> expressions in typed fields by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/522
* fix(schema): accept an integer no_output_timeout, and anchor auto_rerun_delay by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/523
* fix(schema): accept code_signing on macOS and machine executors by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/524
* fix: keep caches for up to 30 days by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/525
* fix(schema): make experimental.notify optional, and allow observability by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/526
* fix(schema): accept gcp_auth on docker images by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/527
* fix: accept setup_remote_docker's options, and warn on resource_class by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/528
* fix(schema): accept any job group name, and keys the compiler allows by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/529
* fix: don't check an Xcode version given by a parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/530
* fix: don't look up an executor whose name is built from a parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/531
* feat: resolve requires against the jobs a matrix expands to by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/532
* fix: don't check a checkout method or depth given by a parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/533
* fix: check a parameter given a reference by type, not by its text by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/534
* fix: read an anchored scalar, or an alias of one, as its value by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/535
* fix: don't check parameters under a top-level key the compiler ignores by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/536
* fix: resolve a steps parameter's commands the way steps are resolved by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/537
* fix: warn, not error, on a machine image, class or Xcode version missing from the catalog by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/538
* feat: recognise the install_signing_bundle step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/539
* feat: recognise the with_tool_cache step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/540
* feat(schema): describe run.teardown by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/541
* feat(schema): describe top-level setup and functions by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/542
* feat(schema): describe a release job's validation by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/543
* feat(schema): check a workflow job's name, serial-group and filters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/544
* fix: check the steps in pre-steps and post-steps by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/545
* fix: place schema errors at the right key by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/546
* fix: warn about unknown options on built-in steps by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/547
* feat: warn about step shapes the compiler recovers from by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/548
* feat: warn about executor settings the compiler ignores or deprecates by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/549
* fix: read workflow jobs written as a flow sequence by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/550
* feat: warn about approval invocations and single-job matrices by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/551
* feat: warn about conditions a template makes always true by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/552
* feat: mirror the compiler's post-schema checks by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/553
* feat: report a matrix over the compiler's 128-job limit by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/554
* feat: fetch orbs referenced by URL by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/555
* feat: fetch private orbs from GitHub with a GitHub token by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/556
* fix: don't accept or offer a job as a step by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/557
* fix: don't accept an orb command as a workflow job by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/558
* fix: look up an inline or URL orb's executors in the orb by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/559
* fix: check the parameters of an orb job where it's invoked by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/560
* fix: complete a workflow's keys, as `triggers`, and only at its keys by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/561
* fix: complete the keys a job's type allows, and those it doesn't have by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/562
* feat: complete a step's keys, and a command step's parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/563
* fix: point the probe tasks at cmd/dev by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/564
* feat: check in the config survey as cmd/dev/survey by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/565
* feat: complete a workflow job's keys, and the job's parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/566
* feat: complete an executor mapping's name and parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/567
* feat: complete the steps of a workflow job's pre-steps and post-steps by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/568
* feat: complete the values of enum and boolean parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/569
* feat: complete the keys of a workflow job's filters and matrix by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/570
* feat: complete the status a required job must have by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/571
* feat: complete the contexts of a workflow job by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/572
* feat: complete a command's parameters key by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/573
* feat: complete an executor's keys once its type is written by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/574
* feat: complete the top-level keys and the version by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/575
* feat: complete the definitions of pipeline parameters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/576
* feat: complete a job's resource class and the body of its machine or macos by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/577
* feat: complete the keys of a docker image and its credentials by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/578
* feat: complete in the job invocations of a job group by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/579
* feat: complete the version of a declared function by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/580
* feat: complete inside inline orbs by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/581
* feat: hover on a step to show the command it runs by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/582
* feat: hover on a workflow's job to show the job it runs by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/583
* feat: hover on a job's executor to show the executor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/584
* fix: read descriptions as YAML text by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/585
* feat: hover on a function's step or declaration by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/586
* feat: hover on an orb's declaration to show the orb by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/587
* fix: don't fetch again what a finished fetch has just remembered by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/588
* feat: hint at a newer version of a declared function by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/589
* feat: check function step ids once commands are expanded by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/590
* chore: list each PR once in the changelog by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/591
* fix: error on a machine image of a family the catalog lacks by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/593
* fix: don't warn on an executor parameter without a default by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/594
* fix: read steps written as a flow sequence by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/595
* fix: complete the version through the server by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/596
* fix: complete a workflow's triggers by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/597
* fix: complete only the steps a run step's teardown can hold by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/598
* fix: don't offer steps in a step's value by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/599
* feat: complete the values of built-in steps' keys by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/600
* feat: complete a function step's flags by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/601
* feat: complete a release job's validation by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/602
* fix: read a quoted job name in a workflow by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/603
* fix: accept a step named by a parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/604
* fix: allow one unnamed invocation of a job group among named ones by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/605
* fix: accept any development label in an orb reference by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/606
* fix: warn on a shell given as a list, instead of an error by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/607
* fix: warn on a null matrix parameter, instead of a missing one by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/608
* fix: match a requires to a job named with a pipeline value by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/609
* fix: check parameter references in quoted strings by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/610
* fix: report schema errors inside flow sequences and mappings by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/611
* fix: read a workflow job's arguments given as a flow mapping by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/612
* fix: error on a parallelism below 1 by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/613
* fix: error on a key other than branches or tags in a job's filters by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/614
* fix: error on a docker_layer_caching that isn't a boolean by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/615
* fix: error on an empty save_cache key, and check teardown reruns by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/616
* fix: error on a job parameter with a reserved name by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/617
* fix: error on a matrix parameter the job doesn't declare by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/618
* fix: error on a parameter with a blank name by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/619
* fix: don't call a build job unused when there are no workflows by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/620
* fix: error on a job with no type from it or its executor by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/621
* fix: error on a command that calls itself by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/622
* fix: error on a setting given both inside a machine map and beside it by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/623
* fix: warn on an approval job named as no job could be by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/624
* fix: warn on a step condition string that can't be an expression by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/625
* fix: error on a regular expression the compiler can't compile by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/626
* fix: don't look up an orb named whole by a pipeline parameter by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/627
* fix: accept a list of steps inside a list of steps by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/628
* fix: follow how the compiler resolves a requires naming several jobs by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/629
* fix: resolve the orbs an inline orb declares for its own use by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/630
* chore: retry curl commands for task install by @pete-woods in https://github.com/CircleCI-Public/circleci-yaml-language-server/pull/631


**Full Changelog**: https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.6...0.41.0

## [0.40.6](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.5...0.40.6) (2026-09-25)


### Bug Fixes

* build every release target with goreleaser, and Linux statically ([#512](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/512)) ([959b68a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/959b68afd1a9964517d095556a8f43492818d612))

## [0.40.5](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.4...0.40.5) (2026-09-24)


### Bug Fixes

* count an inline orb's commands used by the orb itself ([#510](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/510)) ([6a58a86](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6a58a869ea5dd7149af2b298776cfe3baa256dc4))

## [0.40.4](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.3...0.40.4) (2026-09-24)


### Bug Fixes

* accept the orb placeholder that orb-tools fills in ([#509](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/509)) ([833c905](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/833c90593afb2df96a32b98a82b6fdf3269a5a5f))
* check a step against the command, not a same-named job ([#506](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/506)) ([fae34c5](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/fae34c5ca7c65068125d2c72cacfdf4ddfda56fd))
* count orbs and commands passed as steps to a step as used ([#507](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/507)) ([c05804d](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/c05804d3caf76a92dcf2aaca917522428ce886a0))
* stop caching lookup failures and serving stale orb sources ([#504](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/504)) ([e2b7f07](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e2b7f07f4b2ce99b87f188188a90bbf77179f764))
* stop checking parameter and pipeline references as strings ([#508](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/508)) ([b1a6e05](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b1a6e05e1944ff70caef4193a7e15c18d1b84ebc))

## [0.40.3](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.2...0.40.3) (2026-09-24)


### Bug Fixes

* stop definition crashing on a pair whose key is yet to be typed ([#501](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/501)) ([f77b5b6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f77b5b6fa37b7f312ae4b296df165b1ae38305b8))
* stop malformed and unfinished configs from crashing the server ([#497](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/497)) ([b644a30](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b644a30d4a5d8b9eb1d25eda1397a51bba3c6a74))


### Performance Improvements

* stop recompiling queries, the schema and regexps per request ([#499](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/499)) ([a4e9ae1](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a4e9ae143a23cc30812b1b5352e28ab17b7c0ade))

## [0.40.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.1...0.40.2) (2026-09-24)


### Bug Fixes

* attach the extension debugger over IPv4 ([#495](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/495)) ([d468595](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d4685957dd47c15a516a74ed597ea62d9fa67676))

## [0.40.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.40.0...0.40.1) (2026-09-24)


### Bug Fixes

* stop image completion from crashing the server ([#490](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/490)) ([64dec62](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/64dec6265d0f31a2c7fe70950fcd41311c69d5f9))

## [0.40.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.39.0...0.40.0) (2026-09-23)


### Features

* share and expire Docker Hub and namespace lookups ([#489](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/489)) ([9a88f12](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9a88f126c6b24a86e1ff2eed31608acfbeaa8f78))
* use slog for logging ([#481](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/481)) ([91e34e3](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/91e34e366956f8f0ccb4ea48bd098f6e1b108b96))


### Bug Fixes

* restore debug build task ([#488](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/488)) ([4561c58](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/4561c58a11ad5f772c3982c78f85dc5e70388833))
* stop reporting Docker Hub failures and clone URLs as missing things ([#479](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/479)) ([5a50206](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5a50206065e8cd9b8ce75e5d8f1da8a8b16b9273))

## [0.39.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.38.1...0.39.0) (2026-09-18)


### Features

* build arm64 Windows versions ([#471](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/471)) ([88dde1f](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/88dde1ff79e1d8774c0d1890f84ac0b41b4f0b49))


### Bug Fixes

* restore major/minor orb upgrade hints for partial pins (PIPE-9822) ([#469](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/469)) ([78e2d3d](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/78e2d3d511f78bd1fb09eb3685bad1289d7ab9b2))

## [0.38.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.38.0...0.38.1) (2026-09-15)


### Bug Fixes

* skip orb upgrade diagnostics for partial pins (PIPE-9822) ([#467](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/467)) ([611b5a7](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/611b5a78c8df93255ec2569a482ee246665819d7))

## [0.38.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.37.1...0.38.0) (2026-09-02)


### Features

* use V3 orb APIs, with GraphQL fallback for CircleCI Server ([#461](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/461)) ([80e8e42](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/80e8e421ec5ce1f4dc9c680ad12729df4505e583))

## [0.37.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.37.0...0.37.1) (2026-08-31)


### Bug Fixes

* accept Docker gen2 resource classes ([#456](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/456)) ([1a40c23](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1a40c23fece2d17aabb1dd63643f876b6dfffbab))
* allow `when` on store and workspace steps ([#453](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/453)) ([6b3bd68](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6b3bd68215fdd806cf9637a33c7dd9971523f4af))
* **schema:** allow when on all built-in steps via shared definition ([#459](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/459)) ([3cd64f0](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/3cd64f0959c1787d28462a33ead1ceadf4883f54))

## [0.37.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.36.1...0.37.0) (2026-08-05)


### Features

* **schema:** add support for URL orbs ([#454](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/454)) ([0c39a29](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0c39a2912a390a3e9601455ffb9f29e966f6aa66))

## [0.36.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.36.0...0.36.1) (2026-07-14)


### Bug Fixes

* diagnostics on large .circleci/config.yml files taking ~80 seconds and consuming excessive CPU/RAM. ([#450](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/450)) ([2493f86](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/2493f869ae750842c0746c37a46a9eaccecada79))
* warn instead of erroring on deprecated machine/Xcode images ([#451](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/451)) ([d1ad403](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d1ad4038b2055f3a5ab6cee2802cc72640d8c53a))

## [0.36.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.35.3...0.36.0) (2026-07-06)


### Features

* source machine images and resource classes from the offerings API ([#443](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/443)) ([2e09889](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/2e09889a0a2dc5fc55679c54913d8c33ccf9774e))

## [0.35.3](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.35.2...0.35.3) (2026-06-25)


### Bug Fixes

* **WEBEX-208:** list contexts without env vars for validation ([#446](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/446)) ([4cd516e](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/4cd516ecf21a49e4d5e31467aed8c45d5b2e554e))

## [0.35.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.35.1...0.35.2) (2026-06-22)


### Bug Fixes

* **WEBEX-208:** context validation (API errors and context name lookup) ([#432](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/432)) ([5db8022](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5db802283596b85b108ba4c0153e5ac9709331be))

## [0.35.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.35.0...0.35.1) (2026-06-02)


### Bug Fixes

* Remove EOL'ed Xcode versions ([#439](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/439)) ([437f8f8](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/437f8f8ab74d606b96a1f6dacc0999556f175215))

## [0.35.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.34.0...0.35.0) (2026-05-22)


### Features

* Add new Q2 2026 Android and Windows images ([#436](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/436)) ([eb5af82](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/eb5af822bda4ebe714f00c57f7f1775d910c4f89))

## [0.34.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.33.1...0.34.0) (2026-05-13)


### Features

* Add new Q2 2026 linux images ([#433](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/433)) ([dd6778b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/dd6778b4363df0bcd7be6023ee43a093caa60565))

## [0.33.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.33.0...0.33.1) (2026-05-12)


### Bug Fixes

* Update gen2 resource class names ([#430](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/430)) ([9a2ab45](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9a2ab457e8dd7291379fe69c4a420bb965671c4a))

## [0.33.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.32.0...0.33.0) (2026-05-05)


### Features

* embed schema in binary to ease distribution ([#426](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/426)) ([9c78adf](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9c78adfda88b8d04f163915d00ddae129889838b))

## [0.32.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.31.0...0.32.0) (2026-04-27)


### Features

* Add Xcode 26.4.1 ([#423](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/423)) ([debaef4](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/debaef49ba54df4409bca7b06b9492a34108cd3b))
* link to job-groups docs ([#424](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/424)) ([0307867](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0307867822b725aea11ebeaad31431fd90979cc1))

## [0.31.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.30.0...0.31.0) (2026-04-17)


### Features

* Add Emacs client (circleci-yaml-mode) ([#418](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/418)) ([0a7b5f9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0a7b5f9c134d36d7656d2959696a78db512eb636))


### Bug Fixes

* address MELPA packaging requirements for circleci-yaml-mode ([#421](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/421)) ([9139b91](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9139b91e202d55c923a16dcf96ca309ebdf24e87))

## [0.30.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.29.0...0.30.0) (2026-04-13)


### Features

* Add Xcode 26.5 ([#413](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/413)) ([eb8bfbe](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/eb8bfbe4c2e221d0f078268a7aa34d7d81482a20))
* **PIPE-5445:** add job-groups AST, parser, and schema support [4/6] ([#408](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/408)) ([a55cc3b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a55cc3b96b19e02ccc7bb36adebe2cb1f4a78aef))
* **PIPE-5445:** add job-groups LSP services [6/6] ([#410](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/410)) ([f18a2ea](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f18a2ead5c119e4aca9e2d33dcce4d6ce127eb0c))
* **PIPE-5445:** add job-groups validation [5/6] ([#409](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/409)) ([6f41298](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6f412983d581e6b2b998666f04a861044dcac9aa))

## [0.29.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.28.0...0.29.0) (2026-04-03)


### Features

* Add Xcode 26.4 ([#411](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/411)) ([795bcbe](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/795bcbed0a71d5baacb7d398e3efa89a1ddb6fc8))


### Bug Fixes

* fix flaky tests using real Dockerhub ([#404](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/404)) ([5ef7ece](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5ef7ece2675edfcbf38df59144e0f6d98a4b9c23))
* use /releases/latest endpoint in pre-release script ([#399](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/399)) ([e71e150](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e71e150fa41334bc48722130e9fc77f93c6bcece))

## [0.28.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.27.0...0.28.0) (2026-02-16)


### Features

* Remove EOL M1 and M2 Mac resource classes ([#394](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/394)) ([0752a29](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0752a298b425636887e0c4da1ae8c2ce40183a7a))


### Bug Fixes

* print on stderr to avoid violating LSP in stdio mode ([#378](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/378)) ([e20fa5b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e20fa5ba92e71a7c94b857150d354c2fd1c14c8d))

## [0.27.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.26.0...0.27.0) (2026-02-09)


### Features

* Add gen2 linux resource classes and images ([#391](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/391)) ([3e9b0ad](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/3e9b0ad8cb1f7695525010346223a2ddb6dcb869))
* Add XCode 26.3.0 ([#393](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/393)) ([c3454ee](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/c3454eef138abbb76e00500a2ab9671d31610335))

## [0.26.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.25.0...0.26.0) (2026-01-15)


### Features

* [PIPE-5387] add "terminal" shorthand for upstream job requires array ([#389](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/389)) ([52b2250](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/52b22508d6bd45bb8440c6dd34175bff854f5309))
* Add Xcode 26.1.1 and 26.2.0 ([#386](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/386)) ([ccc0070](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ccc0070c0678a0df84ab29e182fe79da73cccc5d))
* **EXEC-5710:** Add support for `shallow` checkout type ([#376](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/376)) ([a6fb080](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a6fb0803504b3feaed601be171d24d0e51bafba6))
* Extend the `requires` schema of a workflow job ([#387](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/387)) ([bd4f687](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/bd4f68773d5e8d22bf37f550a0474fd0c17cca96))

## [0.25.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.24.0...0.25.0) (2025-11-06)


### Features

* suppress errors/warnings/diagnostics via comments ([#385](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/385)) ([262b22d](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/262b22d9216b0c9a300d7cf78f3eaf62f1c0fec0))

## [0.24.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.23.0...0.24.0) (2025-10-28)


### Features

* Add Mac M4 resource classes and new Xcode versions ([#383](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/383)) ([01f23f7](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/01f23f721bacf2e72c4268e3ba7f12191f862b7e))
* Add Windows server 2025 current images ([#381](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/381)) ([8afc1a6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8afc1a6b1fa5dcb6e99944ca0bc967b5ae1d1fda))

## [0.23.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.22.0...0.23.0) (2025-10-22)


### Features

* Support expression-based filters in VS code extension ([#379](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/379)) ([c383399](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/c383399fa416884e8c6e99b5ec4de238ad486da3))

## [0.22.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.21.0...0.22.0) (2025-10-20)


### Features

* Add new 2025 Q3 Android image ([#373](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/373)) ([1ea7eec](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1ea7eec434d56a09f7f62cc66e48a21a4280d726))
* Add new 2025 Q3 Windows Images ([#375](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/375)) ([f01b675](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f01b67589f987ca227bdca4c19067fa1fdf6b2ee))
* Consolidate schemas into just schema.json ([#377](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/377)) ([9dc80f2](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9dc80f29545ff7dca55d3010401d7676132f35f9))

## [0.21.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.20.0...0.21.0) (2025-10-06)


### Features

* Add lock jobs and improve job JSON schema validations ([#370](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/370)) ([e42c4d3](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e42c4d3b19e217cb21a782aa90614a07b497dc91))
* uncomment linux cuda 13 default ([#369](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/369)) ([35c674a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/35c674a8c99dc6ba7c01e6685b85498f18639d07))

## [0.20.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.19.1...0.20.0) (2025-10-01)


### Features

* add method to checkout step fields ([#365](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/365)) ([faf0966](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/faf0966910c5fcb43b9555e78b59304b55c979b6))

## [0.19.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.19.0...0.19.1) (2025-09-30)


### Bug Fixes

* environment variable lookup ([#364](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/364)) ([8dc40d9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8dc40d971ccea538b4cc13b6fd679ace457875c9))

## [0.19.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.18.0...0.19.0) (2025-09-30)


### Features

* make a release ([#362](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/362)) ([ae62ab9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ae62ab9890206edd0dab2959cb86113236498744))


### Bug Fixes

* correct a bad pattern in schema ([#342](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/342)) ([b882fe6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b882fe6d3151f518e7fb895616df07279bebb26c))
* support Docker images with SHA256 digests ([#340](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/340)) ([72e27a8](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/72e27a8aac7ccb3cfd7688068c295954e5f5a679))

## [0.18.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.17.1...0.18.0) (2025-09-26)


### Features

* [PIPE-5019] Handle `no-op`, `approval`, and `release` job types ([#358](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/358)) ([8fdb325](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8fdb325c630bb03fbda3c61705ff918ca028316a))

## [0.17.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.17.0...0.17.1) (2025-09-25)


### Bug Fixes

* need to force a release ([#356](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/356)) ([7a6de27](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/7a6de27b63983b0969717a5cf529a1ee9053ab6b))

## [0.17.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.16.0...0.17.0) (2025-08-26)


### Features

* add validation for values of step rerun fields ([#350](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/350)) ([d7d2f7e](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d7d2f7e14debcb252d2f19ed15e5ca0b7120aa86))

## [0.16.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.15.0...0.16.0) (2025-08-22)


### Features

* [PIPE-5246] add support for workflow auto-reruns ([#348](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/348)) ([f417e55](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f417e5579155b963176f726bd115ae4b01773618))

## [0.15.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.14.2...0.15.0) (2025-08-19)


### Features

* [PIPE-5246] add support for step auto-reruns ([#346](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/346)) ([a8056ce](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a8056ce08f066adbb381ec7fc54d101f8676f7b6))
* Introduce new retention field ([#339](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/339)) ([4c37882](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/4c37882e7e0219cb377156295d555b848d940e06))

## [0.14.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.14.1...0.14.2) (2025-08-01)


### Bug Fixes

* force release-please PR to update version  ([#344](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/344)) ([07ed568](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/07ed56823bbb198787952d415bc78e17fc52ead5))

## [0.14.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.14.0...0.14.1) (2025-06-16)


### Bug Fixes

* need to force a release-please PR ([#337](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/337)) ([1cb6280](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1cb62801f7cad8a0bf2c8a0f705c2b97dd610970))

## [0.14.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.13.0...0.14.0) (2025-04-25)


### Features

* Update job references to support overrides ([#328](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/328)) ([1758e45](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1758e4529c04d3a127c4044d0769b51caf58c23b))

## [0.13.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.12.1...0.13.0) (2025-02-27)


### Features

* PIPE-5084 Update job references to support serial groups ([#325](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/325)) ([cc5e970](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/cc5e97019c9424f021dcfb6a9c0df57e939b5f5e))

## [0.12.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.12.0...0.12.1) (2024-12-12)


### Bug Fixes

* updated Snyk scanning ([#320](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/320)) ([6af84e8](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6af84e8361db888f4c46215e32fa8d9c5001ee82))

## [0.12.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.11.1...0.12.0) (2024-11-27)


### Features

* [LIFE-450] Update Ubuntu images ([#311](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/311)) ([d8bf965](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d8bf965831f6309dd1f5a289453a8f2d6820750c))
* extend the schema of the requires stanza ([#315](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/315)) ([d64302f](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d64302f23458895239823630a5737fe3b22f7069))


### Bug Fixes

* remove deprecated class ([#302](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/302)) ([8247a72](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8247a725244cd2bace684ea847e65a90da9df2f2))
* update to current ubuntu version ([#307](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/307)) ([ad47e11](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ad47e113714f9175b01384cfb5800360ed6e45ac))

## [0.11.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.11.0...0.11.1) (2024-05-23)


### Bug Fixes

* update go version for macOS build ([#295](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/295)) ([e9b455d](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e9b455d27fd867ffe6f036648d2d24869f554afc))

## [0.11.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.10.1...0.11.0) (2024-05-23)


### Features

* add resource classes and images for Windows & GPU executors ([#293](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/293)) ([c095783](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/c0957839b4608b12690c0e05197fccccce7e34ef))

## [0.10.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.10.0...0.10.1) (2024-05-13)


### Bug Fixes

* update ubuntu version ([#290](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/290)) ([ff4140b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ff4140b11e69612cfce0adb39c6bcb43bd8e9ac0))

## [0.10.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.9.3...0.10.0) (2024-04-08)


### Features

* add latest ubuntu versions ([#288](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/288)) ([f8b8254](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f8b8254905c57a0f00572c247698180baf345e45))


### Bug Fixes

* add new xcode versions ([#278](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/278)) ([481c839](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/481c839a84d5866b5ded37470f9656810d30dd0b))
* return right values from custom commands ([#286](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/286)) ([cf24e71](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/cf24e7139a007aec88c814a9dcf1ff934a2f99bc))

## [0.9.3](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.9.2...0.9.3) (2024-02-20)


### Bug Fixes

* build binary using static linking ([#271](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/271)) ([770540b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/770540bd84ea9630453aba058f150266cb411336))
* go to definition for local orbs were not working ([#274](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/274)) ([b089c7b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b089c7b32914549a4a032d746e0834d15253e81b))
* remove false positive of unused jobs ([#275](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/275)) ([575c3f6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/575c3f626011cb03adc69c389fbd54f8f802a0b7))
* remove parsing error for local orbs ([#273](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/273)) ([bbfa6b6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/bbfa6b600cededd964c235225f4105a52c431400))
* resource classes windows medium and windows large not correctly detected ([a964dac](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a964dac3f32adf56b5502dadab6d3b153b881470))
* send diagnostics when config couldn't be parsed ([#262](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/262)) ([5c374dc](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5c374dce7b94dffc2eae72950352dad1b3035f76))
* valid images ([#269](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/269)) ([a384470](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a38447094216d5dfdfba032407690c223b2addb4))


### Reverts

* fix: build binary using static linking ([#276](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/276)) ([7d17703](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/7d177039e324cded0e4ab70293384e0d07e4f0a8))

## [0.9.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.9.1...0.9.2) (2023-12-13)


### Bug Fixes

* error when passing an enum to a string param ([#259](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/259)) ([23019c3](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/23019c36275b68d3fe2318f963625997c42258fd))

### Security fixes

* update Go version to 1.21.5 following [CVE-2023-45285](https://pkg.go.dev/vuln/GO-2023-2383) & [CVE-2023-39326](https://pkg.go.dev/vuln/GO-2023-2382) ([#260](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/260)) ([63e912b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/63e912bb8f2c21a4e8aca7ba7d9dd57ffd07abf2))

## [0.9.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.9.0...0.9.1) (2023-11-29)


### Bug Fixes

* fix release process ([#255](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/255)) ([664dc03](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/664dc030ac160faeb4e31796e4066e108a1b8299))

## [0.9.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.8.4...0.9.0) (2023-11-28)


### Bug Fixes

* update xcode versions ([#254](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/254)) ([8c75190](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8c75190add027ce3b598fbdf1ab6de07382f321e))

## [0.8.4](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.8.3...0.8.4) (2023-11-21)


### Bug Fixes

* forcing release undraft on tag ([#249](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/249)) ([8b27318](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8b273187d852f9a4b27d87ed409fe2175b5d63fb))

## [0.8.3](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.8.2...0.8.3) (2023-11-20)


### Bug Fixes

* release is now in 2 steps ([#247](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/247)) ([ddfb064](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ddfb0645068e55f83f5a4df3cdcca18069ee422f))

## [0.8.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.8.1...0.8.2) (2023-11-20)


### Bug Fixes

* fix release issues ([#246](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/246)) ([19cff91](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/19cff919ba2b40ca269f551e71c2587862b28bc5))

## [0.8.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.8.0...0.8.1) (2023-11-07)


### Bug Fixes

* add support for xcode version 15.0.0 ([#240](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/240)) ([ed5fce9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ed5fce9dae25ed19e75b4eb18484cba0fe06041a))
* detect orb used in job parameters ([#231](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/231)) ([24efc32](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/24efc32be225f00793086281c7a4ea4156c46004))

## [0.8.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.7.1...0.8.0) (2023-10-19)


### Features

* add setup true in the returned outline of the ls ([#219](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/219)) ([f2afe22](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f2afe22b6117737123dc73cb74334366212c420b))
* documentSymbols returns an error if file does not exist ([#229](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/229)) ([5541d4a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5541d4a4c2ae38c04af75beec8ddc72ccc7397d7))


### Bug Fixes

* do not remove files that do not exist on disk from `FileCache` ([#232](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/232)) ([f2c6a82](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f2c6a82c15a4b7b44c5bbdf8bd1c84b31b0d1fc1))

## [0.7.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.7.0...0.7.1) (2023-10-12)


### Features

* [DEVEX-1088] add warn when executor param has no default value ([#203](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/203)) ([55d99f1](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/55d99f10828a473d58c51e6b0486c318e7f91b78))
* DocumentSymbols also parse file from fs if cache failed ([#215](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/215)) ([6e5a53e](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6e5a53e8ffdb03747b76d7d60967eddf152ade0f))


### Bug Fixes

* parameter flagged due type mismatch even it shouldnt ([1487fd9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1487fd9bf5114fdf1fdc6fdf881d1fe35a1b309b))
* remove deperecated macos resource class from auto complete and flag them as errors ([1354662](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/135466207c5d99c4506b294307d6bbde6377c1b1))

## [0.7.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.6.1...0.7.0) (2023-10-03)


### Features

* [DEVEX-1088] add warn when executor param has no default value ([#203](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/203)) ([55d99f1](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/55d99f10828a473d58c51e6b0486c318e7f91b78))


### Bug Fixes

* remove deperecated macos resource class from auto complete and flag them as errors ([1354662](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/135466207c5d99c4506b294307d6bbde6377c1b1))

## [0.6.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.6.0...0.6.1) (2023-09-26)


### Bug Fixes

* add spawning process user agent ([#202](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/202)) ([c309045](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/c309045c448c870bbdb9a88ccac8d250951c286b))
* add user agent and version ([#201](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/201)) ([677d518](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/677d518420fb820a159c393fda470422080f61d6))

## [0.6.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.5.2...0.6.0) (2023-07-03)


### Features

* validate resource_class in job definition ([b8f5bc7](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b8f5bc772cad34726f813edfdbe553e27a55c70c))


### Bug Fixes

* docker image replace ([37926a1](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/37926a1e1396d9c885218e3b3c75ac8e11be199c))
* Update public schema to match docker versions ([7cb67aa](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/7cb67aafd18dffa3818c3b155979fa9bd38d1e03))

## [0.5.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.5.1...0.5.2) (2023-06-05)


### Bug Fixes

* Allow aws_auth to be given with oidc_role_arn ([9494ff2](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9494ff244d8c020c0552854ac76108ca0812823a))
* change diagnostic location for param executor default value ([2843cac](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/2843cac7cfa31976d9c70e7a5ce11f9b43efc284))
* Changed the Xcode supported versions ([49603c8](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/49603c89fbe1bd2d22e8d65550504b5b9b30baec))
* Do not raise error when the orb can not be downloaded ([61d96d4](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/61d96d4b6a32f5c7e52184b251248f655bc74cc4))

## [0.5.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.5.0...0.5.1) (2023-05-16)


### Bug Fixes

* Fix `Parameter is not defined` appearing when it shouldn't ([464ecfd](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/464ecfd56cc2a1a26d6663a71a480dbc0e70682f))
* Fix Authenticate message not updating when logging in ([9bf223f](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9bf223f08870e1671d5db0dc1361c8cb84974194))
* Fix semantics not working on orbs ([9fe567a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/9fe567ad097877fdbf0d8a571c2658545329c703))

## [0.5.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.4.0...0.5.0) (2023-05-03)


### Features

* Autocomplete custom resource classes ([59480ec](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/59480ec46254e3d40d6d4f8513fce25b85a96556))
* On "orb does not exist", suggest authenticating ([92cca70](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/92cca700613def609af1f26096c7022f8c351d65))


### Bug Fixes

* Allow docker image not to have tags ([8ff989a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8ff989a729f87cb2d1a9e26a280e7d307472fe92))
* Fix `Request testDocument/definition failed` ([f01a7a5](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f01a7a5621312f13086d658d46b199a609951df8))
* Semantic not working on some orbs definition ([e25163b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e25163b7faa6cb89fa445d2e04c706748aca11c3))
* Update Ubuntu 2004 and Ubuntu 2204 versions ([312cd86](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/312cd8636a315554a5a80defe26a06e1ac59d15b))

## [0.4.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.3.3...0.4.0) (2023-04-25)


### Bug Fixes

* Fix LS crashing when trying go-to-def on an orb ([0f54a5a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0f54a5a48e081f53dcdd66542b024bbb8b07d55f))

## [0.3.3](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.3.2...0.3.3) (2023-04-11)


### Bug Fixes

* Added M1 resource class ([701e9c9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/701e9c9b98ec83ac8cb1b85d07d4c8d1ac46709c))
* Fix orb version with git pipeline parameter ([f498207](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f49820768b4a9e84ffd91c29ed405843802609f7))
* Fix LS crashing on nil node ([fd573cd](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/fd573cdf1c2957d2cb55085048bd7b72a7e5af3d))
* Fix orb's references not being recognized ([813a807](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/813a8071c7ef3ffacfc0f6d07c5c229488744ed6))
* Fix step `deploy` is not recognized ([665fe68](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/665fe6844e74d2e6a54716186f307b7088a0c93c))

## [0.3.2](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.3.1...0.3.2) (2023-03-24)


### Bug Fixes

* Fix LSP not starting because of port already being used ([1d4533c](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1d4533c542eb569f8afda0eba20987c3f3ac85cc))

## [0.3.1](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.3.0...0.3.1) (2023-03-23)


### Bug Fixes

* Fix error on spawn ([96a303f](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/96a303f9c4509d85982ff3eff3e3cc4cce34b709))

## [0.3.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.2.0...0.3.0) (2023-03-23)


### Features

* Added getWorkflows command ([14957bd](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/14957bd130467b5c80c49b50cc6ba5d19331067d))
* code outline & breadcrumbs ([#112](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/112)) ([e8390c6](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/e8390c65f09e525249c18ae4aeb2f1af32cd6f12))


### Bug Fixes

* added machine bool field to ast for outline fix ([de1dbf2](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/de1dbf23591fea69459c64c2d5e015601bd5114d))
* updated valid xcode versions ([cf1bd6d](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/cf1bd6d55e9f32d209c06ddfb435af3f0f08a5d3))
* **definition:** Fix orb parameter definition ([faa58b1](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/faa58b14174468991aca7b7c35af20f7d5578a4e))

## [0.2.0](https://github.com/CircleCI-Public/circleci-yaml-language-server/compare/0.1.15...0.2.0) (2023-03-09)


### Features

* Added a detailed parsing of an orb string ([7a8168c](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/7a8168cbf8ee0dea632eda59d568912906e034f0))
* Added autocomplete of built-in CCI env variables ([#98](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/98)) ([6bd5479](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/6bd5479468c1352fde43e3d22d917f36e46e9782))
* Added autocomplete of env_var_name parameters and `environment` field ([5018ef5](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5018ef554c289effa9ba9b81eeb1ab1ffbc30b40))
* Added autocompletion for context env variables ([d26b851](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/d26b8513f690e621b32e33b6f2f4ff1b95c549cc))
* Added autocompletion for project env variables ([b8bfffd](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b8bfffd3e6ef6f8b726bdd10178968d18fcb716a))
* added new ubuntu machine ([#116](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/116)) ([ce25d17](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ce25d17d4cb486a3fe7027a347a45ade97c56338))
* Autocomplete orb versions ([5ba2a60](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/5ba2a60311e45e460fdc003b8e2a69613ec5b24e))
* Check and validate namespace of executor ([#96](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/96)) ([f0915bd](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f0915bdf8bc10510e9d1af5bacc5a6bae36541c3))
* telemetry for autocompletion ([#110](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/110)) ([8756e86](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/8756e86ef58b1f3f6bb2ffd5ff68883753952480))
* Validate `context` variable inside job reference ([b471bab](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b471babe64dbdf5aa25929dd581b4680eb88cedb))


### Bug Fixes

* Default values not recognized in job parameters of type `steps` ([f319f8a](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/f319f8a50dffca1f1bfe7456aff5502355a124d1))
* Default values not recognized in job parameters of type `steps` ([1fdeaa8](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/1fdeaa8cad7590edd3e1517f0b9e3a1bad12730c))
* different error messages for non-existing orbs vs wrong version orbs ([#106](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/106)) ([db534e9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/db534e95ba5ec89a4360da17c7bcba3f1db77738))
* Fix executor name not being correctly parsed with short hand syntax ([b8ca5b7](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b8ca5b7a9ba1707eb1546a99e09d4ca44acff4a1))
* Fix invalid executor as being wrong orb's executor ([eca0aa9](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/eca0aa97ce9ce325c7cd2241789eab940742b26f))
* Fix slack message ([77a6f97](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/77a6f97c3c4b681bb8a38f139b9d64f7fff83d65))
* Fix slack message ([b336867](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/b336867ee272a637cbd26c784a6c6bdd8167a7da))
* fixed incorrect suggestion "A new major version exists" when using a non-semver orb version ([ba8d1ed](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/ba8d1eda8ce6b3125bcbf37d152cc5464e0a2579))
* fixed invalid syntax validation for parameter entered in-line ([bfe3443](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/bfe3443e93e391dfd18bb3e2eb4d4a69f5a42a8c))
* Fixed various problems involved with anchors/aliases ([17f439b](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/17f439b555605e66bb0da9f74f88c795ab7426e8))
* Improve error message when dealing with an unknown executor reference ([a2a6f20](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/a2a6f209007609a8e2981523d9c01e3013340765))
* min prop warning when using multiple merge keys ([#107](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/107)) ([225ddf4](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/225ddf4dd05572dfa9e4703eceedb7e0ab4b6565))
* No more false errors on self hosted runners ([4cb1b2f](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/4cb1b2f01dc7a73a09a8c4d1e6e243b8696de8fd))
* raise an error if an undeclared parameter is passed to a job/command ([16029fb](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/16029fb48e1a8c0dd5d965d8809fc524da2ca156))
* string values for step type parameters must be existing command name ([#81](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/81)) ([4b27ad5](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/4b27ad5cbe16bf44c103e407808ec7174ea51db1))
* When hovering on orb's method it doesn't shows issue in the problems tab ([#97](https://github.com/CircleCI-Public/circleci-yaml-language-server/issues/97)) ([0b21d32](https://github.com/CircleCI-Public/circleci-yaml-language-server/commit/0b21d323affccbef9c9f43460a9df1e53929f61a))

## 0.1.14 (2023-01-17)

-   Support for YAML object merging (merge keys)
-   Support for YAML alias and anchors inside step definitions
-   Support for parameter values written as multi-lines
-   Replaced unintelligible diagnostic "Must validate one and only one schema ..." with more meaningful diagnostic
-   Autocompletion for orb names
-   Improved testing
-   Fix and refactor Orbs caching
-   Fixed parameter default values not recognizing orb executors

## 0.1.13 (2022-12-08)

-   Added newly supported xcode versions to validation
-   Fix: Job executors can contain anchors
-   Fix: Empty executors, pipeline parameters, orbs and commands are no longer
    marked as invalid
-   Fix: Crash when parameter value is not of the expected type
-   Fix: Unknown parameters

## 0.1.10 (2022-12-08)

-   Support for anchors and aliases in syntax validation
-   Fix `machine: true` being marked as deprecated when using a self-hosted
    instance of CircleCI (only available when using the official CircleCI VSCode
    extension)
-   Fix a bug where an orb's version marked as invalid, but was not
-   Added code action (quick fix) when an orb is outdated
-   Added code action (quick fix) to delete `version: 2` inside the `workflows`
    attribute, which is deprecated, when using a version 2.1 configuration
-   Added end to end tests

## 0.1.9 (2022-12-05)

-   Support of private orbs when using self hosted instance of CircleCI (only
    available when using the official CircleCI VSCode extension)
-   Update the supported Ubuntu versions

## 0.1.8 (2022-11-28)

-   Add autocomplete for docker images
-   Introduce support of private orbs
-   Support parameters inside docker images
-   Update supported XCode versions
-   Fix a bug where an orb would appear unused when appearing only in post/pre
    steps
-   Fix `docker` keyword not being highlighted in the right color
-   Improve documentation

## 0.1.7 (2022-11-22)

-   Syntax validation
-   Syntax highlighting
-   Go-to-definition
-   Go-to-reference
-   On-hover documentation and usage hints
-   Autocompletion
