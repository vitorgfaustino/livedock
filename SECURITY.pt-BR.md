# Política de segurança

O LiveDock é software experimental e self-hosted. Nenhuma versão concluiu
auditoria de segurança independente e nenhuma versão é recomendada para
exposição direta à internet.

A versão principal está em [SECURITY.md](SECURITY.md).

## Reporte de vulnerabilidade

Não abra issue pública para vulnerabilidade.

Use **GitHub Security Advisories** no repositório:

1. Abra o repositório no GitHub.
2. Selecione **Security** → **Advisories**.
3. Escolha **Report a vulnerability**.

Se advisories privados não estiverem habilitados, contate os mantenedores pelo
canal privado indicado no perfil do repositório. Não envie segredos ou
credenciais de câmeras na primeira mensagem.

Inclua componente e versão/commit afetados, impacto, passos de reprodução,
possibilidade de exposição de credenciais ou streams e mitigação sugerida. Não
inclua URLs reais de câmeras, credenciais, IPs privados, hostnames ou dados
pessoais. Use placeholders ou um caso sintético mínimo.

## Versões suportadas

A primeira Beta oficial, `0.1.0-beta.1`, está publicada. Não há release estável.
O desenvolvimento ativo está em `develop`; commits antigos, forks e artefatos
não publicados não são suportados.

## Princípios

- Privacy Mode habilitado por padrão e sem telemetria obrigatória.
- Credenciais de câmera cifradas com AES-GCM e Android Keystore, limitadas ao
  endpoint RTSP autorizado.
- Sessões e catálogos gerenciados com chave separada do Android Keystore; a
  senha da conta não é persistida.
- Assinatura Android e Ed25519 do Server são operações offline do mantenedor.
  Chaves privadas nunca vão para CI, contêineres, Server ou agentes de IA.
- Releases do Server usam assinatura Ed25519 destacada e verificação offline do
  manifesto, dos hashes e do registro de homologação Android.
- CI de pull request usa permissões de leitura, sem secrets e com actions
  fixadas por SHA.
- `livedock-admin` é local, interativo, sem senha em argumentos, variáveis ou
  arquivos; a redefinição revoga sessões Web na mesma transação.
- URLs de câmera são sanitizadas; logs não devem conter credenciais, tokens ou
  URLs privadas completas.
- Acesso a câmeras é autorizado por usuário e por dispositivo. Tokens de
  dispositivo e credenciais RTSP são segredos diferentes.
- O modo Standalone continua funcionando sem Server.

## Limitações conhecidas

- O [ciclo nativo](docs/administration/NATIVE-LIFECYCLE.pt-BR.md) exige
  bootstrap, lista de revogações e chave pública Ed25519 com pin obtidos por
  canal independente. Um pacote não pode trocar a própria âncora de confiança.
  Checkpoints locais são sensíveis e dependem do controle de root, não da
  assinatura Ed25519 da release. Se não for possível comprovar as autorizações
  atuais, a recuperação permanece offline.

- Beta oficial `0.1.0-beta.1` publicada; não há release estável nem auditoria
  independente.
- APK `0.1.0-beta.1` assinado e publicado. Artefatos Alpha preservados mantêm
  suas assinaturas históricas. Não existe artefato de distribuição sem
  assinatura. O pacote debug `LiveDock Dev` não é distribuível.
- A verificação de desenvolvedor Android pode exigir o fluxo avançado em alguns
  dispositivos. O projeto não contorna políticas do dispositivo.
- RTSP é texto claro; use LAN confiável ou VPN. RTSPS não é suportado pelo
  player atual.
- MediaMTX oficial `1.21.4`, sem fork; advisories upstream se aplicam.
- Durante falha da Control API, novas conexões continuam sujeitas à
  autorização. Uma sessão existente pode continuar entregando mídia até
  encerramento seletivo, expiração, desconexão ou interrupção pelo
  administrador. O watchdog nativo contém automaticamente quando uma
  revogação crítica não confirmada excede a tolerância (30 s padrão), mas isso
  não é um limite universal de entrega. Consulte as
  [limitações do watchdog](docs/administration/MEDIA-WATCHDOG.pt-BR.md).
- HTTPS, ICE/WebRTC, Safari/H.265, NAT e cargas longas não estão completamente
  homologados.
- O par de chaves Ed25519 oficial do Server existe; a chave pública e o pin do
  fingerprint estão registrados em `deploy/trust/`. A chave privada permanece
  offline e criptografada com AES-256-CBC. Ainda não há release oficial assinada
  do Server; instalação/atualização oficial não assinada falha fechada.
- GHCR e automação Docker estão preparados, mas desativados. O perfil nativo é a
  prioridade; o socket Docker do host não deve ser montado em jobs.
- A imagem Docker não inclui `livedock-admin`. A recuperação no Compose não está
  homologada nesta release; a instalação nativa é o caminho suportado. Consulte
  [Recuperação administrativa](docs/administration/ADMIN-RECOVERY.pt-BR.md).

## Segredos

Se encontrar um segredo: não exiba o valor, trate como comprometido, rotacione
na origem, remova do arquivo e da árvore de trabalho e lembre que o histórico Git
continua contendo o valor. Reescrita de histórico exige aprovação do mantenedor
e backup testado. Revise também logs de CI, assets de release e anexos de issues.

## Fora de escopo

Gravação, detecção de objetos, reconhecimento facial, relay em nuvem,
transcodificação e bypass de políticas Android/Google estão fora do escopo da
Beta atual. Autenticação, autorização, isolamento de credenciais, SSRF,
sessões, verificação de releases e recuperação administrativa estão no escopo.
