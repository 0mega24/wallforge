{
  description = "wallforge: wallpapers from your colour palette";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs, ... }:
    let
      inherit (nixpkgs) lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      rev = self.shortRev or self.dirtyShortRev or "unknown";

      wallforge =
        pkgs:
        (pkgs.buildGoModule.override { go = pkgs.go_latest; }) {
          pname = "wallforge";
          version = "0-${rev}";
          src = self;
          vendorHash = "sha256-bWYc/YpUVO/LZvR23g8tk9nKzP5lnQ5GrTm2vJht79c=";
          subPackages = [ "cmd/wallforge" ];
          env.CGO_ENABLED = 0;
          # The same values as the Makefile's LDFLAGS.
          ldflags = [
            "-s"
            "-w"
            "-X github.com/0mega24/wallforge/internal/version.Version=${rev}"
          ];
          nativeBuildInputs = [ pkgs.makeWrapper ];
          # PNG output calls rsvg-convert; a tool already on PATH still wins.
          postInstall = ''
            wrapProgram $out/bin/wallforge --suffix PATH : ${lib.makeBinPath [ pkgs.librsvg ]}
            install -Dm644 -t $out/share/wallforge/palettes palettes/*
          '';
          meta = {
            description = "Wallpapers from your colour palette";
            homepage = "https://github.com/0mega24/wallforge";
            license = lib.licenses.mit;
            mainProgram = "wallforge";
          };
        };
    in
    {
      packages = forAllSystems (pkgs: {
        default = wallforge pkgs;
        wallforge = wallforge pkgs;
      });

      overlays.default = final: _: { wallforge = wallforge final; };

      nixosModules.default =
        { config, pkgs, ... }:
        {
          options.programs.wallforge = {
            enable = lib.mkEnableOption "wallforge";
            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
              defaultText = lib.literalExpression "wallforge.packages.\${system}.default";
              description = "The wallforge package to install.";
            };
          };
          config = lib.mkIf config.programs.wallforge.enable {
            environment.systemPackages = [ config.programs.wallforge.package ];
          };
        };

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
