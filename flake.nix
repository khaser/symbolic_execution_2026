{
  description = "Symbolic execution course environment";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-25.11";
    nixpkgs-unstable.url = "github:nixos/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs, nixpkgs-unstable, ... }:
    let
      systems = [ "x86_64-linux" ];
      forAllSystems = f: nixpkgs-unstable.lib.genAttrs systems (system: f {
        pkgs = nixpkgs-unstable.legacyPackages.${system};
        stablePkgs = nixpkgs.legacyPackages.${system};
      });
    in
    {
      devShells = forAllSystems ({ pkgs, stablePkgs }: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go
            pkgs.gcc
            pkgs.gopls
            pkgs.gnumake
            pkgs.pkg-config
            stablePkgs.z3
          ];

          env = {
            CGO_ENABLED = "1";
            # Use the Go from nixpkgs instead of downloading a toolchain.
            GOTOOLCHAIN = "local";
            CGO_CFLAGS = "-I${stablePkgs.z3.dev}/include";
            CGO_LDFLAGS = "-L${stablePkgs.z3}/lib -Wl,-rpath,${stablePkgs.z3}/lib";
          };

          shellHook = ''
            export LD_LIBRARY_PATH="${stablePkgs.z3}/lib''${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
          '';
        };
      });
    };
}
