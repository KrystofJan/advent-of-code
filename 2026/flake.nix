{
  description = "advent-of-code";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
    zig-overlay.url = "github:mitchellh/zig-overlay";
  };

  outputs = inputs @ {
    self,
    nixpkgs,
    zig-overlay,
  }: let
    system = "x86_64-linux";
    pkgs = import nixpkgs {
      inherit system;
      overlays = [
        zig-overlay.overlays.default

        # Make pkgs.zig be the nightly from zig-overlay
        (final: prev: {
          # For reproducibility, prefer a dated nightly instead:
          zig = final.zigpkgs."master";
        })
      ];
    };
  in {
    devShells.${system} = import ./shell.nix {inherit pkgs;};
  };
}
