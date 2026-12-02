# Recuperação administrativa do LiveDock

Este guia cobre a recuperação local de uma conta administradora em um LiveDock
Server self-hosted. Aplica-se à instalação nativa em Linux e ao perfil Docker
Compose suportado. Não cobre credenciais de câmeras, tokens de dispositivos ou
recuperação remota de conta.

A versão em inglês está em [ADMIN-RECOVERY.md](ADMIN-RECOVERY.md).

> Use somente em um host que você administra. Os comandos param o Server, leem o
> banco SQLite e substituem um hash Argon2id. Eles não imprimem a senha nem a
> gravam em log. Nunca cole uma senha em chat, issue, variável de shell ou
> argumento de comando.

## 1. Identificar a instalação

### Nativa

Caminhos padrão:

```text
/opt/livedock/current/bin/livedock-admin
/etc/livedock/server.env
/etc/livedock/master.key
/var/lib/livedock/livedock.db
/var/lib/livedock/livedock.db-wal
/var/lib/livedock/livedock.db-shm
/var/log/livedock/
/var/backups/livedock/
```

Confirme o caminho do banco em `/etc/livedock/server.env` (`LIVEDOCK_DB`) e o
nome do serviço:

```bash
systemctl status livedock-server
grep '^LIVEDOCK_DB=' /etc/livedock/server.env
```

### Docker Compose

O perfil Compose monta o banco sob o diretório de estado configurado em
`LIVEDOCK_STATE`:

```text
${LIVEDOCK_STATE}/database/livedock.db
${LIVEDOCK_STATE}/master.key
${LIVEDOCK_STATE}/server.env
```

Confirme o mount e o serviço:

```bash
docker compose -f deploy/compose.yml config
docker compose -f deploy/compose.yml ps
```

A imagem é `scratch` e contém apenas o binário do Server. Ela **não** inclui o
`livedock-admin`. Use o binário estático do bundle correspondente no host,
contra o banco montado, conforme a seção 7.

## 2. Requisitos de acesso

- Root ou conta com permissão para parar/iniciar o serviço e ler/gravar o banco
  e a chave-mestra.
- Terminal local interativo. Não execute os prompts de senha por pipe, job de
  CI, automação remota ou agente de IA.
- Binário `livedock-admin` da arquitetura do host (AMD64 ou ARM64).
- Espaço livre para um backup consistente do banco.

## 3. Backup antes da recuperação

Pare o serviço para evitar escrita durante a cópia:

```bash
sudo systemctl stop livedock-server
```

Crie um diretório root-only e copie banco, chave-mestra e arquivo de ambiente:

```bash
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
BACKUP="/var/backups/livedock/manual/$STAMP"
sudo install -d -o root -g root -m 0700 "$BACKUP"
sudo cp -a /var/lib/livedock/livedock.db "$BACKUP/livedock.db"
sudo cp -a /etc/livedock/master.key "$BACKUP/master.key"
sudo cp -a /etc/livedock/server.env "$BACKUP/server.env"
sudo chmod 0600 "$BACKUP"/*
sudo chown root:root "$BACKUP"/*
```

Se `sqlite3` estiver disponível, use a API de backup online antes de parar ou
valide a cópia:

```bash
sqlite3 "$BACKUP/livedock.db" 'PRAGMA integrity_check;'
```

Registre checksums:

```bash
sudo sh -c "cd '$BACKUP' && sha256sum livedock.db master.key server.env > SHA256SUMS"
sudo chmod 0600 "$BACKUP/SHA256SUMS"
```

Não versione o backup, a chave-mestra ou o arquivo de ambiente. Guarde o backup
em mídia criptografada e com acesso controlado.

## 4. Verificar a senha atual

Execute como root (ou dono do serviço) no host:

```bash
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db \
  -username <administrador> \
  -verify
```

A ferramenta lê a senha do terminal sem eco e imprime apenas:

```text
PASSWORD_MATCH=yes
```

ou

```text
PASSWORD_MATCH=no
```

Se a senha conferir, reinicie o serviço e investigue cliente, credencial salva,
normalização Unicode ou autofill. Não redefina sem necessidade.

## 5. Redefinir a senha

Redefina somente após confirmar a conta e com o serviço parado:

```bash
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db \
  -username <administrador> \
  -reset
```

A ferramenta:

1. exige digitar `RESET`;
2. lê a nova senha e a confirmação sem eco;
3. valida a política de 12–128 caracteres;
4. grava um novo hash Argon2id;
5. revoga as sessões Web do usuário na mesma transação;
6. não altera câmeras, permissões, dispositivos ou outros usuários.

Não existe endpoint Web de reset nem reset automático. A senha não é registrada
em log.

## 6. Reiniciar e validar

```bash
sudo systemctl start livedock-server
sudo systemctl status livedock-server
curl -fsS http://127.0.0.1:8080/healthz
```

Depois:

1. Abra o proxy reverso HTTPS e entre com a nova senha.
2. Confirme que câmeras, permissões e outros usuários permanecem iguais.
3. Abra `/devices` e revise os dispositivos pareados.
4. Confirme que as sessões Web antigas não são mais válidas.

## 7. Docker Compose (não homologado)

Esta release **não** oferece um caminho de recuperação testado dentro do
contêiner. A imagem do Server é `scratch` e não contém o `livedock-admin`; não
tente `docker exec` nela. O caminho alternativo no host abaixo é orientação
para ambiente de homologação isolado, não um procedimento de produção
suportado. Valide antes de confiar nele.

1. Pare o contêiner do Server para evitar escrita no SQLite:

   ```bash
   docker compose -f deploy/compose.yml stop server
   ```

2. Use o binário `livedock-admin` do bundle correspondente à arquitetura do
   host. O binário é estático e não precisa do runtime do contêiner:

   ```bash
   sudo ./bin/livedock-admin-linux-amd64 \
     -db "${LIVEDOCK_STATE}/database/livedock.db" \
     -username <administrador> \
     -verify
   ```

3. Faça backup do banco, da chave-mestra e do arquivo de ambiente em
   `${LIVEDOCK_STATE}` antes de redefinir, conforme a seção 3.
4. Execute `-reset` com o mesmo caminho de banco.
5. Restaure o ownership se a ferramenta do host tiver alterado. O contêiner do
   Server roda como UID/GID `10001:10001`; o banco precisa continuar legível e
   gravável por esse usuário. Não altere recursivamente o ownership de todo o
   diretório de estado sem consultar a documentação do Compose.
6. Inicie o contêiner:

   ```bash
   docker compose -f deploy/compose.yml start server
   docker compose -f deploy/compose.yml ps
   ```

7. Valide health e login pelo proxy reverso HTTPS.

O caminho alternativo no Compose não foi homologado para produção. A instalação
nativa é o caminho de recuperação suportado nesta release. Valide o caminho do
Compose em ambiente de homologação isolado antes de usá-lo.

## 8. Impacto da redefinição

| Acesso | Após a redefinição |
|---|---|
| Sessões Web do usuário | **revogadas** na mesma transação |
| Hash da senha | substituído por novo Argon2id |
| Câmeras | preservadas |
| Permissões de câmera | preservadas |
| Outros usuários | preservados |
| Dispositivos gerenciados | preservados |
| Access Tokens de dispositivos | **permanecem válidos** até expiração ou revogação explícita |
| Refresh Tokens | **permanecem válidos** até expiração ou rotação |
| Credenciais RTSP | **permanecem válidas** até expiração ou revogação explícita |
| Chave-mestra e `server.env` | não são alterados |
| Sessões Web de outros usuários | não são alteradas |

A redefinição **não** revoga dispositivos pareados nem tokens já emitidos. Se a
conta pode ter sido comprometida, após entrar:

1. abra `/devices`;
2. revogue todo dispositivo que não seja explicitamente confiável;
3. confirme a revogação das sessões RTSP/HLS/WebRTC correspondentes;
4. rotacione qualquer credencial de câmera que possa ter sido exposta;
5. revise os logs do Server em busca de acesso inesperado;
6. considere rotacionar a chave-mestra somente com migração documentada e
   backup, pois ela recifra os segredos armazenados.

## 9. Rollback

Se a redefinição causar um problema não previsto, pare o serviço e restaure o
backup do banco:

```bash
sudo systemctl stop livedock-server
sudo install -o livedock -g livedock -m 0600 \
  /var/backups/livedock/manual/<timestamp>/livedock.db \
  /var/lib/livedock/livedock.db
sudo rm -f /var/lib/livedock/livedock.db-wal /var/lib/livedock/livedock.db-shm
sudo systemctl start livedock-server
```

No Compose, pare o contêiner do Server, restaure o banco em
`${LIVEDOCK_STATE}/database/`, preserve UID/GID `10001:10001` e inicie o
contêiner novamente.

Restaurar o banco também descarta escritas posteriores ao backup. Os backups de
`master.key` e `server.env` só são necessários se a configuração mudou;
restaurá-los sem necessidade pode tornar dados cifrados ilegíveis.

## 10. Limitações

- A senha original não é recuperável; só é possível verificar ou substituir.
- A ferramenta não revoga Access Tokens, Refresh Tokens ou credenciais RTSP por
  padrão.
- A ferramenta não oferece recuperação remota, reset por e-mail ou perguntas de
  segurança.
- A causa de uma divergência de credencial é específica do ambiente e deve ser
  investigada separadamente.
- Não use nomes reais de administradores, senhas, hashes ou caminhos de backup
  em documentação, issues ou exemplos.
