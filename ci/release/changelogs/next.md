#### Breaking Changes

- **TALA only.** TALA is now the only built-in layout engine across the CLI, Go and D2.js. Dagre and ELK have been removed, along with Dagre's spacing controls, the `--elk-*` flags and the deprecated `getELKGraph` D2.js export. Diagrams using the old default may change shape. `d2 fmt` rewrites `vars.d2-config.layout-engine: dagre` or `elk` to `tala`.

#### Features 🚀

#### Improvements 🧹

#### Bugfixes ⛑️

<!-- When this release changes D2.js, add a “#### D2.js <npm version>” section here. -->
