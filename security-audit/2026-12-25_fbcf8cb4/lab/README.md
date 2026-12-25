# Lab test code for V1, V2 and V3

This is test code for a disposable virtual machine. It is not part of the product. The results are in `../ADDENDUM-lab-tests.md`.

**Do not run it on a machine that you want to keep.** It builds and runs the code of this repository. The V3 test needs root. Use a virtual machine that holds no key and no credential, with a firewall outside it that blocks your private networks. Delete the machine afterwards.

| File | Copy to | Finding |
|---|---|---|
| `testdata/agent/lab_v1_test.go.txt` | `agent/` | V1: rules, `allow_mutations`, capture off |
| `testdata/server/lab_v1_test.go.txt` | `server/` | V1: capture switch on the server side |
| `testdata/sandbox/lab_v2_test.go.txt` | `sandbox/` | V2: Host header through the worker proxy |
| `testdata/sandbox/lab_v3_test.go.txt` | `sandbox/` | V3: Podman gateway. It needs `lab_v2_test.go` in the same package. |

The files have the ending `.go.txt` and are below a directory named `testdata`. Thus no Go tool and no format check on this repository reads them. Remove the ending `.txt` after the copy.

## How to run

Run every command from the root of a checkout inside the virtual machine. The tests ran with Go 1.26.11 and Podman 5.4.2.

Preparation. V1 needs a local PostgreSQL server with a role that can create databases. Put its connection string in `ARTEX_PG_DSN`. Without a reachable server the V1 tests in `agent/` skip, and a skipped test is not a result.

```sh
cp -r security-audit/2026-12-25_fbcf8cb4/lab/testdata/. .
for f in agent/lab_v1_test.go server/lab_v1_test.go sandbox/lab_v2_test.go sandbox/lab_v3_test.go; do mv "$f.txt" "$f"; done
export ARTEX_PG_DSN='postgres://<user>:<password>@127.0.0.1:5432/<database>?sslmode=disable'
unset HTTP_PROXY HTTPS_PROXY ALL_PROXY http_proxy https_proxy all_proxy
```

V1 and V2:

```sh
go test ./agent -count=1 -v -timeout 20m -run TestLabV1
go test ./server -count=1 -v -timeout 20m -run TestLabV1
go test ./sandbox -count=1 -v -run TestLabV2
```

V3 needs two local images: `localhost/lab-worker:1` and `localhost/lab-proxy:1`. They hold the real wrapper and proxy binaries on a small Debian base.

```sh
CTX=.lab/ctx; mkdir -p $CTX
CGO_ENABLED=0 go build -o $CTX/artex-exec-wrap ./cmd/artex-exec-wrap
CGO_ENABLED=0 go build -o $CTX/artex-egress-proxy ./cmd/artex-egress-proxy
cat > $CTX/Containerfile <<'E'
FROM docker.io/library/debian:trixie-slim AS worker
RUN groupadd -g 10001 exec && useradd -u 10001 -g 10001 -d /home/exec -m -s /bin/bash exec \
 && mkdir -p /workspace /usr/local/lib/artex-pycache/workspace /usr/local/lib/artex-pycache/tmp /usr/local/lib/artex-pycache/home/exec
COPY artex-exec-wrap /usr/local/bin/artex-exec-wrap
USER 10001:10001
FROM worker AS proxy
COPY artex-egress-proxy /usr/local/bin/artex-egress-proxy
ENTRYPOINT ["/usr/local/bin/artex-egress-proxy"]
E
sudo podman build --target worker -t localhost/lab-worker:1 $CTX
sudo podman build --target proxy -t localhost/lab-proxy:1 $CTX
sudo systemctl start podman.socket
go test -c -o .lab/sandbox.test ./sandbox
T="$PWD/.lab/sandbox.test"
(cd sandbox && sudo LAB_V3_SOCKET=/run/podman/podman.sock "$T" -test.v -test.run TestLabV3)
```

Negative controls:

- **V2 and V3 on the base.** Copy the two `sandbox` files into a work tree of `f72dd7bb`. Run `TestLabV2` there, and run V3 with `-test.run 'TestLabV3PodmanGateway/network'`.
- **V3 with a firewall.** Block TCP port 18099 on every interface except loopback in the firewall of the virtual machine. Then run V3 again.

Read the lines that contain `VERDICT`. The value `INVALID` means that a control failed or gave no output, so that case proves nothing. A Go result of `PASS` alone does not confirm a finding. The V3 output of the base contains a generated network name. Remove addresses from the output before you share it.
