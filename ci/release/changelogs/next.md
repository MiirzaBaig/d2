#### Breaking Changes

- **TALA only.** TALA is now the only built-in layout engine across the CLI, Go and D2.js. Dagre and ELK have been removed, along with Dagre's spacing controls, the `--elk-*` flags and the deprecated `getELKGraph` D2.js export. Diagrams using the old default may change shape. `d2 fmt` rewrites `vars.d2-config.layout-engine: dagre` or `elk` to `tala`.

#### Features 🚀

#### Improvements 🧹

- **Hollow arrowheads.** `circle`, `diamond`, `box`, unfilled `triangle`, `cf-one` and `cf-many` arrowheads are now see-through instead of painted with the diagram background, so they no longer leave a patch on a filled container or shape. [#635](https://github.com/d2lang/d2/issues/635)

#### Bugfixes ⛑️

- **Annotation line breaks.** A `\n` in an annotation string starts a new line, the same way `<br/>` does. A Markdown block keeps the line breaks it was written with. [#3199](https://github.com/d2lang/d2/issues/3199)

<!-- When this release changes D2.js, add a “#### D2.js <npm version>” section here. -->
