# psdk-go

Go 1.22 or newer is required. Run the default test suite with `go test -p 2 ./...`.
On a host with a Bluetooth adapter and the test printers, run the physical-device
tests with `PSDK_GO_TEST_BLUETOOTH_HARDWARE=1 go test -p 2 ./frame/device/bluetooth`.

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
go test -p 2 -tags=allblue ./frame/device/bluetooth/manager
```

The staging target verifies the archive against the checked-in SHA-256 before
installing the library. Linux needs the D-Bus development package. On Windows,
use Git Bash with MinGW objdump and dlltool (or set OBJDUMP and DLLTOOL for your target), add the native directory to PATH for tests and ship allblue_ffi.dll
beside your executable. macOS requires the platform SDK and CoreBluetooth. Ship liballblue.dylib
with your application and configure its runtime library search path.

Both transports use the standard `go.mod` and `go.sum`. Applications enabling the
tag should stage the native library as above and build with
`go build -tags=allblue`.
