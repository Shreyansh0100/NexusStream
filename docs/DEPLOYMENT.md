# Deployment and publishing notes

## GitHub

Publish the final project directory (`NexusStream`) as the repository root. Do not upload a parent folder containing archived development iterations or the compiled `ns` binary. The repository already includes `.gitignore`, tests, a Dockerfile, Compose configuration and a GitHub Actions workflow. Before the first push:

```bash
git status --short
git add .
git commit -m "Polish NexusStream Control Center and broker demo"
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/nexusstream.git
git push -u origin main
```

If `origin` already exists, inspect it with `git remote -v` and use `git remote set-url origin ...` instead of adding a second remote.

## Hosting boundary

The current Control Center deliberately binds to `127.0.0.1:8787`, rejects external Host values and calls the broker directly. It is a local developer/recruiter demo, not a hardened public admin API. The broker TCP listener, Raft peer listener and metrics endpoints also need a deliberate network/security design before internet exposure.

A free sleeping web service with ephemeral storage is not suitable for hosting a durable three-node Raft demo. The broker's state and Raft metadata need persistent storage, and this project's existing cluster launcher assumes three local broker processes. Do not claim a Render free deployment is a persistent distributed cluster.

A safe public presentation can start with a static project page and a short recorded local walkthrough. To host the live broker, use a VM with persistent storage and a reverse proxy/authentication layer; keep broker and Raft ports private, expose only an authenticated read-only dashboard, and add explicit rate limits and authorization before enabling publish/commit operations. A single VM hosting three processes is still a single-machine demonstration, not multi-host fault tolerance.

Before choosing a provider, verify its current persistent-disk, process supervision, inbound networking and pricing limits. The deployment manifests in this repository are experimental and do not by themselves provide a secure internet-facing service.

## Local recruiter walkthrough

1. Run `bash scripts/verify.sh` and then `bash scripts/studio.sh`.
2. Show the live topology and explain leader/follower plus term, commit and applied indexes.
3. Publish a keyed event, then poll and commit it in the consumer console.
4. Stop the studio with Ctrl+C before running `bash scripts/rehearse.sh`; both scripts use the same local broker and Raft ports.
5. Explain the single-machine limitation honestly.
