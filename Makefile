# Stage the released channel library for the Go target. PowerShell users can
# run this target from Git Bash with make, curl and openssl installed.
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
target_linux_amd64 := linux-x86_64-gnu
target_linux_arm64 := linux-aarch64-gnu
target_linux_arm := linux-armv7-gnueabihf
target_darwin_amd64 := macos-universal
target_darwin_arm64 := macos-universal
target_windows_amd64 := windows-x86_64
target_windows_arm64 := windows-aarch64
target_windows_386 := windows-i686
# Keep the deployed DLL name used by existing PSDK applications.
OBJDUMP ?= objdump
DLLTOOL ?= dlltool
machine_amd64 := i386:x86-64
machine_386 := i386
machine_arm64 := arm64
target := $(target_$(GOOS)_$(GOARCH))
unixlib := $(if $(filter darwin,$(GOOS)),liballblue.dylib,liballblue.a)
asset := allblue-v0.4.1-$(target).$(if $(filter windows,$(GOOS)),zip,tar.gz)
NATIVE_DIR ?= $(CURDIR)/native/$(GOOS)_$(GOARCH)

.PHONY: allblue-native
allblue-native:
	@set -eu; test -n "$(target)" || { echo "Unsupported target $(GOOS)/$(GOARCH)" >&2; exit 1; }; \
	mkdir -p "$(NATIVE_DIR)"; stage=$$(mktemp -d "$(NATIVE_DIR)/stage.XXXXXXXX"); \
	trap 'rm -rf "$$stage"' EXIT; \
	pin=$$(awk -v asset="$(asset)" '$$2 == asset {print $$1}' allblue-v0.4.1.sha256); \
	curl -fsSL --retry 2 -o "$$stage/archive" "https://github.com/fewensa/allblue/releases/download/v0.4.1/$(asset)"; \
	actual=$$(openssl dgst -sha256 -r "$$stage/archive" | cut -d' ' -f1); \
	test "$$actual" = "$$pin" || { echo "Checksum mismatch for $(asset)" >&2; exit 1; }; \
	if test "$(GOOS)" = windows; then \
	  if command -v unzip >/dev/null 2>&1; then \
	    unzip -p "$$stage/archive" bin/allblue.dll; \
	  else \
	    "$$(cygpath -u "$$WINDIR")/System32/tar.exe" -xOf "$$stage/archive" bin/allblue.dll; \
	  fi > "$$stage/allblue_ffi.dll"; \
	  $(OBJDUMP) -p "$$stage/allblue_ffi.dll" > "$$stage/pe"; \
	  awk 'BEGIN {print "EXPORTS"} $$NF ~ /^allblue_[a-z0-9_]+$$/ {print $$NF; found=1} END {exit !found}' "$$stage/pe" > "$$stage/exports.def"; \
	  $(DLLTOOL) -m $(machine_$(GOARCH)) -D allblue_ffi.dll -d "$$stage/exports.def" -l "$$stage/liballblue.dll.a"; \
	  mv "$$stage/liballblue.dll.a" "$$stage/allblue_ffi.dll" "$(NATIVE_DIR)/"; \
	else \
	  tar -xzf "$$stage/archive" -C "$$stage" lib/$(unixlib); \
	  if test "$(GOOS)" = darwin; then \
	    install_name_tool -id @rpath/liballblue.dylib "$$stage/lib/$(unixlib)"; \
	    codesign --force --sign - "$$stage/lib/$(unixlib)"; \
	  fi; \
	  mv "$$stage/lib/$(unixlib)" "$(NATIVE_DIR)/"; \
	fi; echo "Verified $(asset) $$actual"
