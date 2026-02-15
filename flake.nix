{
  description = "trx OCR translator CLI";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs { inherit system; };
      in {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gopls
            gotools
            curl
            jq
            tesseract
            grim
            slurp
            maim
            slop
            wl-clipboard
            xclip
            mpv
            python3Packages.edge-tts
            charm-freeze
          ];

          shellHook = ''
            echo "tshell dev shell ready"
            echo "Set CEREBRAS_API_KEY before running the CLI"
          '';
        };
      });
}
