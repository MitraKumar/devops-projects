# Trace an image to its Git commit

On a push to `main`, both jobs use the full commit SHA as the image tag. Bash lowercases the repository owner for GHCR, and `GITHUB_ENV` passes the image reference to the publish step. The shared tag identifies the source revision. Each image has its own digest, which you can pin to deploy the exact build.

```bash
image="ghcr.io/${GITHUB_REPOSITORY_OWNER,,}/${IMAGE_NAME}:${GITHUB_SHA}"
docker build --target "$TARGET" --tag "$image" .
echo "IMAGE=$image" >> "$GITHUB_ENV"
```

[Workflow example](../../.github/workflows/request-counter-build.yml)
