# loom-plugin-template

Template for [loom](https://github.com/loom-racing/loom) plugins: separate programs
that add module types to loom, so device-specific code (a seat, a dashboard, a wind fan)
lives in its own repository.

The example module `mydevice.control` shows the common car-part pattern:
- a periodic **keepalive** frame that keeps the device awake,
- a bus signal (0..1) sent as a **command** frame,
- a **status** frame published as a signal,
- a small **page** in loom's UI (`page.go`, `page.html`).

Replace it with your device.

## Start a new plugin

1. On GitHub: **Use this template**, e.g. `loom-racing/loom-audi-seat`. Clone it.
2. Rename:

   ```sh
   NAME=loom-audi-seat
   go mod edit -module github.com/loom-racing/$NAME
   sed -i "s/loom-plugin-template/$NAME/g" flake.nix README.md main.go .gitignore
   ```

3. In `main.go`, set the plugin name and module type (`vendor.device`, e.g. `audi.seat`).
   In `device.go`, write the module.
4. `direnv allow` (or `nix develop`), then `go test ./...`.

## Develop against a running loom

```sh
go build -o ~/.local/share/loom/plugins/loom-plugin-template .
```

Add the module to loom's config (Config page in the UI):

```toml
[[module]]
type = "mydevice.control"
[module.options]
port = "rig"
keepalive_period = "100ms"
```

After rebuilding, press **Save & reload** on the Config page. loom notices the new
binary and restarts the module with it. Plugin log lines appear in loom's log, tagged
with the module name. The CAN workbench shows what the plugin sends.

## Tests

`sdktest` runs the module against an in-memory host, without loom. You can inject
signals, feed CAN frames, and check what the module published and sent. See
`device_test.go`.

The module subscribes asynchronously, so wait for it before feeding frames:
`h.WaitFor(t, h.Port("rig").Subscribed)`.

## Install with Nix

```nix
# flake inputs
loom-plugin-template.url = "github:loom-racing/loom-plugin-template";

# NixOS or Home Manager
services.loom.plugins = [ inputs.loom-plugin-template.packages.${system}.default ];
```

## Updating loom

```sh
go get github.com/loom-racing/loom@main && go mod tidy
nix flake update loom
```

If `go.sum` changed, also update `vendorHash` in `flake.nix`:
1. Set it to `pkgs.lib.fakeHash`.
2. Run `nix build`.
3. Copy the `got:` hash it prints into `vendorHash`.

The hash only covers external dependencies, not loom itself.

## Contributing

Pull requests to this template are closed. For bugs and ideas, please [open an issue](https://github.com/loom-racing/loom-plugin-template/issues). Remove this section in your own plugin.

## Licence

[MIT](LICENSE). In your own plugin, put your name in `LICENSE` or choose another licence.
