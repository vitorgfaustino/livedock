# Operação nativa do LiveDock

[English](NATIVE-LIFECYCLE.md) · [Primeira instalação](../server/INSTALLATION.pt-BR.md)

## Verificar, atualizar e reverter

```sh
sudo livedock-update check /caminho/do/release-set
sudo livedock-update install /caminho/do/release-set
sudo livedock-update rollback
sudo livedock-update rollback <versão>
```

`check` valida o pacote nativo local e informa versões, commit, promoção,
chave, arquitetura, schema suportado e estado do watchdog. Não ativa a
release. Para definir um caminho padrão, coloque um caminho local absoluto
em `/etc/livedock/release-source`, protegido por root. Não use URLs, tokens
nem sintaxe de shell. Uma ferramenta separada pode baixar os arquivos em
modo somente leitura. Transporte direto por Gitea/GitHub não foi
implementado ou homologado. Não há atualização automática.

`install` verifica a release, solicita `YES`, confere schema e espaço, para
primeiro o MediaMTX e cria um checkpoint antes de mudar binários, unidades e
drop-ins. Preserva dados e configurações. A reinstalação exige os mesmos bytes
assinados. Instalações existentes precisam usar schema 9 e o layout esperado
do watchdog. Outros schemas não migram automaticamente.

### Primeira atualização BETA.1 → BETA.2

Após aprovação, use o conjunto BETA.2 nativo assinado para a arquitetura do
host. Confirme a versão BETA.1 em execução, faça e verifique um checkpoint e
rode `livedock-update check` antes da janela de manutenção. Instale com
`livedock-update install` e confirme `/healthz`, Gateway, watchdog e reprodução
autorizada. Compare configurações, permissões, atualizações Android publicadas
e revogações pendentes com o inventário anterior. Guarde o conjunto BETA.1
assinado e seu checkpoint verificado. Em caso de falha, siga a reversão e os
procedimentos de contenção desta página.

No Android, confirme `app.livedock.android`, VersionCode 5 e o mesmo assinante
da BETA.1 instalada (código 4). Envie e publique o APK aprovado pelo painel no
canal configurado. O APP baixa o artefato autenticado e abre o instalador do
Android para confirmação. Verifique sessão gerenciada, catálogo Standalone,
Keystore e preferências. O Android recusa a substituição por um código menor.

### Instalações existentes

Antes de adotar uma instalação legada, identifique o Server em execução em
`/healthz` e o executável efetivo do systemd, incluindo os drop-ins. Compare
com o `--version` do executável instalado e o destino de `current`. Se houver
divergência, pare e verifique um checkpoint privado e offline da instalação
real antes de reconciliar os metadados. Não deduza a versão pelo nome do
diretório nem trate um slot legado sem assinatura como alvo de rollback.

O rollback lista a release coordenada anterior e revalida a assinatura com
chave, pin e lista de revogações **atuais**. Preserva o SQLite atual, incluindo
autorizações, pendências e histórico de VersionCode, e preserva configurações
e watchdog. Não volta para slot legado sem assinatura ou schema incompatível.
Mantenha a confiança offline; nunca restaure um diretório `trust/` antigo.

Após a ativação, teste reprodução autorizada e recusa de uma identidade de
teste revogada. O Server e a Control API autenticada em loopback não comprovam
a reprodução de um stream. Se uma tentativa RTSP imediata retornar 400
durante a republicação dos caminhos, teste a reprodução novamente; esse
código não comprova a recusa de uma identidade revogada. Se houver contenção,
espere que a API de mídia esteja indisponível. Retome somente após revisão pelo
[procedimento do watchdog](MEDIA-WATCHDOG.pt-BR.md).

## Implantação interrompida

`/opt/livedock/.deployment` registra a operação e as versões anterior e alvo.
Enquanto existir, bloqueia a mídia no boot. A permissão volátil para o teste
supervisionado não sobrevive ao reboot. Não apague o journal para forçar a
ativação.

- Falhas de assinatura ou pré-verificação não alteram serviços e dados. Um
  slot inativo pode ter sido retido; preserve-o até investigar.
- Corrija configuração ou serviços e use `sudo livedock-update recover` para
  tentar o alvo já retido. Informe explicitamente a versão anterior para
  recuperar com uma release assinada e compatível. Ao concluir a atualização
  para o alvo, a recuperação mantém a versão assinada anterior elegível para
  rollback. Não há troca de banco.
- Na primeira instalação sem comando instalado, use o `update-release.sh
  recover` obtido por canal independente e, se necessário, forneça verificador
  e opções de confiança. Fonte assinada ausente, rollback legado ou schema
  incompatível exigem assistência offline. Para journal de restauração,
  siga o procedimento abaixo.

Um lock serializa instalação, backup, rollback, recuperação, quarentena e
retomada administrativa. O helper de contenção pode parar a mídia a qualquer
momento.

## Checkpoint e restauração

```sh
sudo livedock-backup create
sudo livedock-backup verify checkpoint.XXXXXXXX
sudo livedock-backup restore checkpoint.XXXXXXXX
```

O backup para os serviços para evitar uploads ou escritas concorrentes,
consolida o WAL via SQLite, verifica integridade e referências, testa a
descriptografia das origens e confere nome, tamanho e hash dos APKs
referenciados. O checkpoint em `/var/backups/livedock` inclui SQLite,
`updates/`, chave-mestra, configurações, estado/marcadores do watchdog,
arquivos systemd e referências à release. O manifesto registra identidade,
versões, schema, contenção, checksums, modos e ownership. O checkpoint **não
é assinado**; armazene-o sob controle de root. A assinatura Ed25519 protege a
release separadamente. Não copie backups para a máquina de desenvolvimento
nem para Git.

A restauração exige a release assinada correspondente e a mesma identidade de
instalação. Antes de alterar os dados, ela cria e verifica um checkpoint de
segurança do estado atual e registra esse checkpoint, com o checksum do
manifesto, no journal de implantação. Preserva os diretórios anteriores
localmente e não substitui confiança, estado atual do watchdog ou bloqueios
root. O checkpoint inclui estado e unidades para recuperação offline; não os
aplica cegamente.

Uma diferença nas páginas físicas do SQLite, por si só, não implica diferença
de autorização. Se o schema, os registros do banco parado ou as configurações
não forem comprovadamente equivalentes, os dados solicitados são restaurados
em disco, mas Server e MediaMTX continuam bloqueados por `.restore-review`;
o código de saída 2 indica revisão offline.

Com os serviços bloqueados, compare revogações, alterações de acesso,
histórico de VersionCode e configurações de segurança com os diretórios
retidos. Para inspecionar diretamente o SQLite consolidado de um checkpoint,
use uma cópia somente leitura ou o modo imutável do SQLite. Uma conexão
comum em modo somente leitura pode criar arquivos auxiliares do WAL e
invalidar o inventário. Para descartar o estado em revisão e voltar ao que
estava ativo imediatamente antes da restauração:

```sh
sudo livedock-backup verify checkpoint.XXXXXXXX
sudo livedock-backup restore checkpoint.XXXXXXXX
```

Use somente o checkpoint indicado na mensagem `Restore recovery`. A ferramenta
revalida a release assinada, o checkpoint e seu vínculo com o journal. Após
`YES`, restaura esse estado e executa as verificações de partida. Respeita a
contenção atual e o estado anterior da mídia. A operação não aprova o snapshot
antigo para uso. `livedock-update recover` não trata journal de restauração.

Se uma restauração for interrompida, execute o mesmo comando com o checkpoint
registrado. Um journal `verified` indica que a equivalência foi comprovada e
resta validar a partida; um journal `offline-review` exige a revisão acima.
Uma interrupção durante a criação do checkpoint de segurança não deixa journal
nem altera dados; os serviços ficam parados, mas iniciam normalmente no boot.
Um journal de release anterior com fase de restauração ausente ou `stopped` é
recusado pela ferramenta nativa. Mantenha os serviços parados e escale; não
apague o journal nem o bloqueio. Não há restauração entre hosts.

Retenha a release ativa e sua fonte assinada, a última versão anterior
elegível, um checkpoint de recuperação verificado e cópias protegidas
manualmente. Não há exclusão automática de checkpoints ou releases.

## Limpeza de APKs

`sudo livedock-backup apk-diagnose` informa quantidades, motivos e bytes
elegíveis. `sudo livedock-backup apk-quarantine` repete a análise com o Server
parado e pede confirmação específica antes de mover arquivos para quarentena
privada no mesmo filesystem. Só é elegível um APK com nome derivado do hash
e sem referência no banco, ou uma parte antiga gerada pelo Server, sem upload
ativo. Arquivos desconhecidos e todo o histórico referenciado são preservados.
A remoção definitiva da quarentena, necessária para liberar espaço, é manual.
O diagnóstico também para os serviços. Agende uma janela de manutenção mesmo
quando não houver intenção de mover arquivos.
