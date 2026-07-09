{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    systems.url = "github:nix-systems/default";
  };

  outputs =
    {
      self,
      nixpkgs,
      systems,
      ...
    }:
    let
      forEachSystem = nixpkgs.lib.genAttrs (import systems);
    in
    {
      formatter = forEachSystem (system: nixpkgs.legacyPackages.${system}.nixfmt);

      packages = forEachSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        rec {
          achivator = pkgs.buildGoModule {
            pname = "achivator";
            version = "1.0.0";

            src = ./.;
            vendorHash = "sha256-zSTKAnjif11JHz0MSd0IqD1yL1ilHB46AmnNlSeJL/0=";

            subPackages = [ "cmd/achivator" ];
            ldflags = [
              "-s"
              "-w"
            ];
          };

          default = achivator;
        }
      );

      apps = forEachSystem (
        system:
        let
          package = self.packages.${system}.achivator;
        in
        {
          achivator = {
            type = "app";
            program = "${package}/bin/achivator";
            meta.description = "Send available achievements through a configurable employee portal";
          };

          default = self.apps.${system}.achivator;
        }
      );

      devShells = forEachSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = [
              pkgs.go_1_26
              self.packages.${system}.achivator
            ];
          };
        }
      );
    };
}
