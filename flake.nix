{
  description = "A very basic flake";

  inputs = {
    nixpkgs.url = "https://channels.nixos.org/nixpkgs-unstable/nixexprs.tar.zst";
  };

  outputs = inputs:
    let
      system = "x86_64-linux";
      pkgs = inputs.nixpkgs.legacyPackages.${system};
      watch = pkgs.writeShellScriptBin "watch" ''
        exec ${pkgs.watchexec}/bin/watchexec --restart --exts go -- ${pkgs.go}/bin/go test ./...
      '';
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          go
          watch
        ];
      };
    };
}
