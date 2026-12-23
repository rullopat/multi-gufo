{ pkgs ? import <nixpkgs> { } }:

pkgs.buildGoModule {
  name = "multi-gufo";
  src = pkgs.lib.fileset.toSource {
    root = ./.;
    fileset = pkgs.lib.fileset.unions [
      ./go.mod
      ./go.sum
      ./cmd
      ./internal
      ./examples/strix-halo.yaml
    ];
  };
  vendorHash = "sha256-2mbQl7xWvcXQ6r/ZhicNlUQOlax7LfpltmhaOUDQZ/A=";

  meta.mainProgram = "multi-gufo";
}
