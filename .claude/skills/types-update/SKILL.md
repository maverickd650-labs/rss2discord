---
name: types-update
description: After editing *_types.go or kubebuilder markers, regenerate the derived files, lint and test in the correct order
disable-model-invocation: true
---

Run this after any change to `api/**/*_types.go` or a `// +kubebuilder:...` marker:

```bash
mise run manifests generate   # CRDs, RBAC, deepcopy and apply configurations
mise run lint-fix
mise run helm-chart-refresh   # copies the CRD and RBAC changes into dist/chart
mise run test
```

Then check that `git diff` shows the expected schema change in `config/crd/bases/`, `dist/install.yaml` and
`dist/chart/templates/crd/`. If a `+kubebuilder:rbac` marker changed, also copy the new rules into
`dist/chart/templates/rbac/manager-role.yaml` by hand.
