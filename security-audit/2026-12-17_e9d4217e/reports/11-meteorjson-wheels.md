<!-- Raw report of a read-only audit subagent. Scope 11-meteorjson-wheels: PyPI wheels meteorjson 3.13.0 and meteorjson-orjson 0.1.0 (sha256 equal to the lock file). See ../REPORT.md for the cross-checked conclusions. -->

# Audit: meteorjson 3.13.0 (x86_64, aarch64) and meteorjson-orjson 0.1.0

## Verdict

**No malicious indicator found**, and the only start-up hook is a narrow, readable import redirect. The Python layer is fully read and benign; the two `.so` files are only partly examined, and a strings pass cannot prove a binary is clean. Nothing was imported or executed. No text addressing an AI agent or reviewer was found in any file.

## 1. meteorjson_orjson-0.1.0 (all 9 files read in full)

`meteorjson_orjson-0.1.0.data/purelib/meteorjson_orjson_startup.pth` is 56 bytes and holds one line:

```
import _meteorjson_orjson; _meteorjson_orjson.install()
```

`meteorjson_orjson_startup.start` is one line: `_meteorjson_orjson:install`.

**At every Python start-up** (when `site` processes the `.pth`):
- `_meteorjson_orjson/__init__.py` is imported. It imports only `sys`, `importlib.machinery.PathFinder` and `os.path.dirname`.
- `install()` then runs `sys.meta_path.insert(0, _OrjsonFinder())`, guarded against double insertion.
- Nothing else runs. `meteorjson` and its `.so` are not loaded at start-up.

**At `import orjson`:**
- The finder matches only `fullname == "orjson"` and returns `PathFinder.find_spec(fullname, [dirname(__file__)], target)`.
- That loads `_meteorjson_orjson/orjson/__init__.py`, which imports `meteorjson` (loading the native `.so`).
- It then sets `meteorjson.orjson = _extension`, `sys.modules["orjson.orjson"] = _extension` and `sys.modules["orjson"] = meteorjson`.

**Effect to note (by design, not hidden):** the finder sits at position 0 of `sys.meta_path`, so it shadows any real `orjson` in every interpreter of that environment.

**Network, file, subprocess, environment, eval/exec use: none.**
- Search: `/usr/bin/grep -rnEI 'socket|urllib|http|subprocess|os[.]system|environ|getenv|eval|exec|open[(]|base64|__import__|compile[(]|ctypes|marshal|pickle|requests'` over the whole shim directory and all `meteorjson/__init__.py` / `.pyi` files returned rc=1 (no match).
- Positive control: same tool and directory with `meta_path|PathFinder` returned 4 lines.
- A byte scan of all 29 non-`.so` files found non-ASCII or control bytes only in `METADATA` (8 bytes, the emoji in the README example) and one TAB in `LICENSE-APACHE`. The shim has no hidden or bidirectional characters.

Other shim files: `METADATA` declares `Requires-Dist: meteorjson>=3.12,<4`; `WHEEL` says `Generator: uv 0.13.13`; the two `orjson-stubs/*.pyi` files are re-export stubs.

## 2. meteorjson platform wheels

**The two wheels agree.** `__init__.py`, `__init__.pyi`, `METADATA`, `py.typed` and the three licence files have identical SHA-256 in both. Only `WHEEL` (platform tags), `RECORD`, the SBOM and the `.so` differ.

- `meteorjson/__init__.py` (701 bytes) contains only `from .meteorjson import *`, `from .meteorjson import __version__` and `__all__`.
- `METADATA` points to `https://github.com/trailofbits/meteorjson` and says "drop-in fork of [orjson](https://github.com/ijl/orjson)", "temporary fork", maintenance "stopping May 31st 2027".
- `WHEEL`: `Generator: maturin (1.16.0)`.

**RECORD check:** every listed file matches its sha256 (urlsafe base64, no padding) and size in all three wheels: 8/8, 10/10 and 10/10 OK. There are no missing and no unlisted files. The `RECORD` line itself carries no hash, as is normal.

**SBOM** (CycloneDX 1.5, produced by `cargo-cyclonedx 0.5.9`):
- Upstream named: VCS `https://github.com/trailofbits/meteorjson`, description "Research fork of orjson, a fast Python JSON library".
- Build path `/home/runner/work/meteorjson/meteorjson` indicates a GitHub Actions runner.
- x86_64 lists 26 crates, aarch64 lists 25. The only difference is `core_detect 1.0.0` (x86 only).
- Crates: associative-cache, bytecount, cc, cfg-if, core_detect, encoding_rs, find-msvc-tools, itoap, jiff-core, libc, multiversion_no_op, no-panic, once_cell, proc-macro2, pyo3-build-config, pyo3-ffi, quote, rustversion, scopeguard, shlex, simdutf8, syn, target-lexicon, unicode-ident, xxhash-rust, zmij.
- **No network, process-spawning or crypto crate is listed.** `cc`, `shlex` and `find-msvc-tools` are build-time helpers; `xxhash-rust` is a non-cryptographic hash; `libc` is raw bindings.
- The SBOM is self-declared and was not checked against the binary.

## 3. Native binaries

`file` reports for both: `ELF 64-bit LSB shared object, ... dynamically linked, stripped` (x86-64 and ARM aarch64). `strings -n 6` gave 654 lines (x86) and 422 lines (arm).

- **Exported symbols** (both): `PyInit_meteorjson`, `dumps`, `loads`, `meteorjson_init_exec`, `meteorjson_fragment_dealloc`, `meteorjson_fragment_tp_new`, `meteorjson_fragmenttype_new`.
- **DT_NEEDED** (both): `libpthread.so.0`, `libc.so.6`.
- **`.comment`** (both): `clang version 22.1.8`, `Linker: LLD 22.1.8`, `rustc version 1.99.0-nightly (ad3d0bc14 2026-07-31)`.

**Imported non-Python libc symbols** (parsed from `.dynsym` by reading bytes):
- x86_64: `malloc realloc free memcpy memmove memset memcmp bcmp strlen __errno_location syscall`.
- aarch64: the same, plus `open read close getauxval`.
- Neither imports `socket`, `connect`, `getaddrinfo`, `execve`, `system`, `popen`, `dlopen`, `fork`, `getenv`, `mmap` or `mprotect`.

**String search.** Case-insensitive pattern over `strings -n 6` covering URLs, IPv4, `/home/ /tmp /etc/ /proc /bin/`, `socket|connect|getaddrinfo|execv|system|popen|dlopen|curl|wget|bash|/sh|.ssh|passwd|token|secret`:
- x86_64: no hit except `PyInit_meteorjson` and the two docstrings (these serve as the positive control).
- aarch64: additionally `Cannot open file at`, `Error while reading from file at` and `hwcap not found/proc/self/auxv`.
- No URL, IP, domain or shell command in either. UTF-16 strings: only `00000000`.
- Module-name strings present: `json`, `dataclasses`, `uuid`, `enum`, `numpy`, `datetime.datetime_CAPI`. Absent: `os`, `subprocess`, `socket`, `ctypes`.

**Points that need a caveat:**
- **`syscall` is imported by both.** On x86_64 the one call site found (0xff41) loads `edi=0xca` (futex), `edx=0x81` (wake, private), `ecx=0x7fffffff`. On aarch64 the site at 0x1fe74 loads `w0=0x62` (futex), `w2=0x81`; the site at 0x1facc loads `w2=0x89` (futex wait-bitset), with its syscall number outside the bytes I decoded. This is consistent with Rust lock primitives.
- **aarch64 `open/read/close/getauxval`:** each has one or two call sites, clustered at 0x1e040–0x1e704 next to the `/proc/self/auxv` string, with `getauxval(16)` and `getauxval(26)`. This is consistent with CPU feature detection.
- **Raw syscall instructions:** x86 `0f 05` count is 0; aarch64 `svc 0` count is 0. The byte pair `cd 80` occurs twice in x86 `.text`; this was not disassembled and may be operand bytes.
- **Entropy:** `.rodata` is 7.11 (x86) and 7.19 (arm), plausible for number-formatting tables but not examined.

## Unproven

- A strings and import-table pass cannot prove either binary clean. No disassembly or decompilation was done.
- My call-site scan covers only direct `call/jmp [rip+x]` (x86) and `bl/b` to PLT stubs (arm). Register-indirect calls to `syscall` would be missed, and no futex-wait site was found on x86.
- The path argument passed to `open` on aarch64 was not traced.
- The binary was not compared against a rebuild of the tagged source, nor against upstream orjson 3.13.0.
- PyPI ownership ("trailofbits"), the lock-file hash match and the existence of the GitHub repository were taken from the task text, not verified here (no network).
- `rustc 1.99.0-nightly` and the SBOM's crate versions were not checked against any registry.
