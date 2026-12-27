# Changelog

## 0.1.0 (2026-12-27)


### ⚠ BREAKING CHANGES

* install the command with go install github.com/omochice/go-covimerage@latest instead of the path that ends with cmd/go-covimerage.

### Features

* add the xml command ([ae058e7](https://github.com/Omochice/go-covimerage/commit/ae058e765cd6e45d629ea0c6f15e171f0f7eb8f0))
* implement basic CLI with write-coverage command ([f7dea64](https://github.com/Omochice/go-covimerage/commit/f7dea64f021385061c9dc2720744f2fe5fdc0640))
* implement basic parser data structures ([7fd2f9b](https://github.com/Omochice/go-covimerage/commit/7fd2f9bd16f570f309e943bc3c0fbd301637f919))
* implement complete profile parser ([003f16a](https://github.com/Omochice/go-covimerage/commit/003f16a0d6075de2ea2274b32a50c8aa0d6dfe3d))
* implement coverage data structures ([ca8baf0](https://github.com/Omochice/go-covimerage/commit/ca8baf0a80d56152d3d3d4d14ccfeb01a9af31df))
* implement function parsing ([d8955a9](https://github.com/Omochice/go-covimerage/commit/d8955a93d35c49348e4c44369b11314c7f9509a1))
* implement function-to-script mapping ([342341e](https://github.com/Omochice/go-covimerage/commit/342341eefa014bbb6376a42d297fba6eea88f46e))
* implement JSON coverage writer ([6b5258a](https://github.com/Omochice/go-covimerage/commit/6b5258a0d872719931cca81a46b1df5c942c044a))
* implement line execution data parsing ([4839247](https://github.com/Omochice/go-covimerage/commit/4839247a681ad52db829516c594436dc465afef8))
* implement profile header parsing ([5427343](https://github.com/Omochice/go-covimerage/commit/542734364d2504498544b632c40f9e8ee32dede7))
* implement profile merger ([6e1ee77](https://github.com/Omochice/go-covimerage/commit/6e1ee77beb31b8e17bab2bc7ff4f4373cf8f88b2))
* implement text report generator ([ee3222b](https://github.com/Omochice/go-covimerage/commit/ee3222beab1111bb6377b175a8d343e6bc8fd032))
* implement XML report generator ([87eea5a](https://github.com/Omochice/go-covimerage/commit/87eea5a54c53908b809a3275d7c06af9e5ead0d0))
* initialize ([460af0d](https://github.com/Omochice/go-covimerage/commit/460af0d48c01be880cb3591f0f95288696ad74d0))
* read Vim profiles from other Go programs ([#2](https://github.com/Omochice/go-covimerage/issues/2)) ([f2860c3](https://github.com/Omochice/go-covimerage/commit/f2860c336aa226139b308cea5d4bf1bbd48cc602))
* warn about functions that cannot be found in their script ([b319be1](https://github.com/Omochice/go-covimerage/commit/b319be1a0136bb12c9998f5e5ab1a522362e5e55))


### Bug Fixes

* count only executable lines at their real position ([aa53764](https://github.com/Omochice/go-covimerage/commit/aa537647e869cfd07485d3bdbafc696cc67334fa))
* keep parsed line numbers aligned with the script ([72c083b](https://github.com/Omochice/go-covimerage/commit/72c083b90f47ae3413678aeb26dbcba6f20dc0aa))
* list each line once in the XML report and use relative file names ([7d253a2](https://github.com/Omochice/go-covimerage/commit/7d253a2759665b9a04ba7a1cbc4d661349287921))
* locate functions in profiles of current Vim and Neovim ([6d456f9](https://github.com/Omochice/go-covimerage/commit/6d456f9231593f76495654351a31c5509fd2ead1))
* read execution counts from profiles of Vim 9.2 ([c554798](https://github.com/Omochice/go-covimerage/commit/c554798b0cb7270a3dab58ffdb84795d0bf6f8d9))
* report errors from writing and closing output files ([6a1d78b](https://github.com/Omochice/go-covimerage/commit/6a1d78bbfc263ff75884b16f1be512efd4008b0d))
