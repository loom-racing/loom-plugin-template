{
  description = "loom plugin: loom-plugin-template";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    # loom is private, so it is fetched over SSH with your key. Update with
    # `nix flake update loom` together with `go get github.com/loom-racing/loom@main`.
    loom = {
      url = "git+ssh://git@github.com/loom-racing/loom";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, flake-utils, loom }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        version = self.shortRev or self.dirtyShortRev or "dev";
      in
      {
        # result/bin/loom-plugin-template; install with services.loom.plugins.
        packages.default = pkgs.buildGoModule {
          pname = "loom-plugin-template";
          inherit version;
          src = ./.;
          subPackages = [ "." ];
          # Build the SDK from the locked loom input instead of letting Go
          # fetch it (which needs credentials while loom is private).
          postPatch = ''
            cp -r --no-preserve=mode ${loom} .loom
            go mod edit -replace github.com/loom-racing/loom=./.loom
          '';
          # Covers external Go dependencies only, not loom itself, so it
          # changes only when go.sum does.
          proxyVendor = true;
          vendorHash = "sha256-pwfSnCFFS2685cV2ZSl5tYHBdq0XXfETI+sQmSPxSVk=";
          ldflags = [ "-s" "-w" "-X main.version=${version}" ];
        };

        devShells.default = pkgs.mkShell {
          packages = [ pkgs.go pkgs.gopls pkgs.gotools loom.packages.${system}.default ];
          # Let plain `go` fetch the private loom module with your SSH key.
          shellHook = ''
            export GOPRIVATE='github.com/loom-racing/*'
            export GIT_CONFIG_COUNT=1
            export GIT_CONFIG_KEY_0='url.git@github.com:.insteadOf'
            export GIT_CONFIG_VALUE_0='https://github.com/'
          '';
        };
      });
}
