{
  description = "loom plugin: loom-plugin-template";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    # Update with `nix flake update loom` together with
    # `go get github.com/loom-racing/loom@main`.
    loom = {
      url = "github:loom-racing/loom";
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
          # Build the SDK from the locked loom input, so that vendorHash
          # does not change with loom.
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
        };
      });
}
