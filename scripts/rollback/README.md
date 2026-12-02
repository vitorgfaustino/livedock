# scripts/rollback

Rollback padrão de um pacote desativado com `pm disable-user`:

```bash
adb shell pm enable --user 0 <pacote>
```

Rollback de um grupo:

```bash
for p in pacote1 pacote2 pacote3; do
  adb shell pm enable --user 0 "$p"
done
adb shell pm list packages -d
```

Regras:

- Reativar somente o grupo que causou a regressão.
- Não usar root, flash, factory reset ou alteração de SELinux como "conserto".
- Se o boot/launcher/ADB falhar, parar e reportar antes de qualquer outra ação.
- Registrar o ocorrido em `reports/phase-02/` e no `CHANGELOG.md`.

Nenhum rollback foi necessário ou executado na Fase 01.
