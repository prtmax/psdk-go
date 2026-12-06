# psdk-go
### Optional ALLBlue BLE transport

The default build uses TinyGo. On desktop hosts, the `allblue` build tag with
cgo enables ALLBlue v0.2.9 for the manager's FF00 printer connections. FF01
notifications supply individual Read packets and FF02 carries writes. ALLBlue
handles chunking and optional FF03 flow control. Custom service-only UUIDs,
explicit TinyGo adapters, raw device handles and service inspection continue
through TinyGo. The legacy manager and BLEConnection use their simulated paths.

To build this checkout with Go 1.22 or newer and a native C compiler:

```sh
make allblue-native
native="$PWD/native/$(go env GOOS)_$(go env GOARCH)"
export CGO_ENABLED=1 CGO_LDFLAGS="-L$native"
if [ "$(go env GOOS)" = darwin ]; then export DYLD_LIBRARY_PATH="$native"; fi
go test -p 2 -modfile=allblue.mod -tags=allblue ./frame/device/bluetooth/manager
```

The staging target verifies the archive against the checked-in SHA-256 before
installing the library. Linux needs the D-Bus development package. On Windows,
use Git Bash with MinGW objdump and dlltool (or set OBJDUMP and DLLTOOL for your target), add the native directory to PATH for tests and ship allblue_ffi.dll
beside your executable. macOS requires the platform SDK and CoreBluetooth. Ship liballblue.dylib
with your application and configure its runtime library search path.

Applications enabling the tag should run
`go get github.com/fewensa/allblue/go@v0.2.9` in their own module, stage the
library as above, and build with `go build -tags=allblue`. The alternate
allblue.mod and allblue.sum bind this checkout's tagged tests without raising
the default SDK's Go toolchain requirement.
