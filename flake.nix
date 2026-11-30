{
  description = "wallforge: wallpapers from your colour palette";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { nixpkgs, ... }:
    let
      inherit (nixpkgs) lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [
            go_latest
            goreleaser
            librsvg # rsvg-convert for PNG output and make gallery
            gnumake
            git
            nixfmt
            actionlint
            zizmor
          ];
          # Use the Go from Nix; never download another toolchain.
          shellHook = "export GOTOOLCHAIN=local";
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
