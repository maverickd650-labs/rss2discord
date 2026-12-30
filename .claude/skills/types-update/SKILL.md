---
name: types-update
description: After editing *_types.go or kubebuilder markers, regenerate the derived files, lint and test in the correct order
disable-model-invocation: true
---

Run these in order after any change to `api/**/*_types.go` or a `// +kubebuilder:...` marker:

1. `mise run manifests` for CRDs and RBAC, then `mise run generate` for deepcopy and apply configurations.
2. `mise run lint-fix`
3. `mise run helm-chart-refresh` to copy the CRD and RBAC changes into `dist/chart`.
4. If a `+kubebuilder:rbac` marker changed, copy the new rules from `config/rbac/role.yaml` into
   `dist/chart/templates/rbac/manager-role.yaml` by hand. Then run `go test ./test/chart -update` with the
   mise-pinned Helm on `PATH` and review the golden diff.
5. `mise run test`

Then check that `git diff` shows the expected schema change in `config/crd/bases/`, `dist/install.yaml` and
`dist/chart/templates/crd/`.
