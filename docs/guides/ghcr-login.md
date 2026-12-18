# Publish to GHCR with the built-in token

GitHub Actions supplies a temporary `GITHUB_TOKEN` for each job. The workflow requests `contents: read` for checkout and `packages: write` for publishing. The login step uses the token directly, so you don’t need to save a personal token in repository secrets.

```yaml
- name: Sign in to GitHub Container Registry
  uses: docker/login-action@v4
  with:
    registry: ghcr.io
    username: ${{ github.actor }}
    password: ${{ secrets.GITHUB_TOKEN }}
```

[Workflow example](../../.github/workflows/request-counter-build.yml)
