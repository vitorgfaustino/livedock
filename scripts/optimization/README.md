# scripts/optimization

Nenhum script de otimização foi executado ou liberado na Fase 01.

Quando a Fase 02 for autorizada, cada grupo deve ter um script próprio, com:

- lista explícita de pacotes (sem curinga);
- verificação de que o pacote está instalado e habilitado;
- `pm disable-user --user 0` por pacote;
- registro do estado anterior em `reports/phase-02/`;
- rollback correspondente em `scripts/rollback/`;
- parada em caso de erro.

Modelo de comando (não executar agora):

```bash
adb shell pm disable-user --user 0 <pacote>
adb shell pm list packages -d
```

Não usar `pm uninstall`, `pm clear`, `settings put`, `reboot` ou `su` sem
autorização específica da fase.
