{pkgs ? import <nixpkgs> {}}: {
  default = pkgs.mkShell {
    buildInputs = with pkgs; [
      zig
      zls
    ];
  };
}
