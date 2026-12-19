#### Breaking Changes

- **Default layout engine.** TALA is now the default layout engine across the CLI, Go and D2.js. Dagre and its spacing controls have been removed. Diagrams using the old default may change shape, and explicit Dagre selections need to be updated (`d2 fmt` automatically replaces `vars.d2-config.layout-engine: dagre` with `tala`). ELK remains available.

#### Features 🚀

#### Improvements 🧹

#### Bugfixes ⛑️

<!-- When this release changes D2.js, add a “#### D2.js <npm version>” section here. -->
