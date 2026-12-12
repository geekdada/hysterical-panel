# Releasing

`VERSION` is the canonical version for the whole app. `frontend/package.json`
must always match it, and release tags use the `v<VERSION>` format.

Releases run entirely through GitHub Actions so `master` branch protection and
required CI checks are always respected.

## 1. Prepare a release PR

Trigger the **Prepare Release** workflow (`.github/workflows/prepare-release.yml`)
from the **Actions** tab on `master`, or via the GitHub CLI:

```bash
# Bump patch (default), minor, or major
gh workflow run prepare-release.yml -f bump=patch
gh workflow run prepare-release.yml -f bump=minor
gh workflow run prepare-release.yml -f bump=major

# Or specify an exact version (e.g. a prerelease)
gh workflow run prepare-release.yml -f version=1.3.0-rc.1
```

Bumping a prerelease such as `1.3.0-rc.1` finalizes it: `patch` and `minor`
both give `1.3.0`. Build metadata such as `1.2.3+build.1` is rejected because
Docker tags do not support `+`.

The workflow:

1. Validates that the target version is valid semver and that tag `v<VERSION>`
   does not already exist.
2. Updates `VERSION` and `frontend/package.json` on a new `release/v<VERSION>`
   branch.
3. Opens a pull request into `master` (`chore(release): v<VERSION>`) and
   dispatches the `CI` workflow on that branch.

## 2. Merge to publish

Once all required CI checks are green, merge the release pull request into
`master`.

Because the merge updates `VERSION` on `master`, the **Release** workflow
(`.github/workflows/release.yml`) triggers automatically:

1. Validates `VERSION` == `frontend/package.json` version and confirms
   `v<VERSION>` does not already exist.
2. Generates the OpenAPI schema, then builds and pushes the multi-arch
   (`linux/amd64`, `linux/arm64`) backend and frontend Docker images to GHCR.
3. Creates and pushes the annotated `v<VERSION>` tag on the merged `master`
   commit, then publishes the GitHub Release listing the `docker pull` commands.

Normal commits and pull requests that do not change `VERSION` do not build or
publish images. You can also run **Release** manually via `workflow_dispatch`
(optionally passing an existing `tag`) to rebuild and republish images or
update an existing release.

## Published Docker image tags

Stable releases publish these GHCR tags:

```text
ghcr.io/geekdada/hysterical-panel-backend:1.2.3
ghcr.io/geekdada/hysterical-panel-backend:1.2
ghcr.io/geekdada/hysterical-panel-backend:1
ghcr.io/geekdada/hysterical-panel-backend:latest

ghcr.io/geekdada/hysterical-panel-frontend:1.2.3
ghcr.io/geekdada/hysterical-panel-frontend:1.2
ghcr.io/geekdada/hysterical-panel-frontend:1
ghcr.io/geekdada/hysterical-panel-frontend:latest
```

Prereleases such as `v1.2.3-rc.1` publish only:

```text
ghcr.io/geekdada/hysterical-panel-backend:1.2.3-rc.1
ghcr.io/geekdada/hysterical-panel-frontend:1.2.3-rc.1
```

The frontend image is built with an empty `VITE_API_BASE_URL` (same-origin API
calls). Put a reverse proxy in front of the UI and backend, or use the root
`docker-compose.yml` nginx setup for local full-stack runs.
