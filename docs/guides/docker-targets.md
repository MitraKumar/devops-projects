# Build two images from one Dockerfile

The migration command exits after applying SQL. The HTTP server keeps running. Named Docker stages let them share a compiler and ship as separate images. Run these commands from `request-counter/`. Omitting `--target` builds the last stage, `server`.

```sh
docker build --target migrations -t request-counter-migrations:1.0 .
docker build --target server -t request-counter:1.0 .
```

[Project example](../../request-counter/Dockerfile)
