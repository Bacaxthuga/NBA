package br.quadranba.app;

/** O motor do Quadra NBA, o mesmo do Windows, compilado em Go. */
final class Nucleo {
    static { System.loadLibrary("quadra"); }
    private Nucleo() {}

    /** Abre o banco e a API local. Devolve o endereço da tela ou "ERRO: motivo". */
    static native String iniciar(String apk, String pasta, String saida, String fuso);

    static native void situacao(boolean redeMedida, boolean foraDaTela);
}
