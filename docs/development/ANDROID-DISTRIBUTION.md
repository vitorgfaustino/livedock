# Distribuição independente do LiveDock APP

Status: **procedimento documentado; nenhum APK foi publicado**. O projeto é
open source, independente da Google Play Store e não possui conta no
Android Developer Console. A distribuição planejada usa APK direto,
`GitHub Releases` quando o repositório público e a release forem autorizados, e
futuramente o LiveDock Server.

## 1. Canais

| Canal | Estado | Uso |
|---|---|---|
| GitHub Releases | planejado; não publicado | APK assinado, `SHA256SUMS`, SBOM, metadados e certificado público |
| Transferência local | permitida com autorização | instalação manual em dispositivo do mantenedor |
| ADB | disponível para desenvolvimento | build debug separado ou APK assinado fornecido pelo mantenedor |
| LiveDock Server | futuro; não implementado | atualização consentida do APP já instalado |
| Google Play Store | fora do escopo | não será usado |
| Android Developer Console | não registrado | nenhuma conta, taxa ou registro de package |

O repositório oficial será público no GitHub quando a publicação for
autorizada. Não há release pública, GitHub Release, GHCR ou APK disponível para
terceiros nesta fase. Qualquer publicação exige autorização específica do
mantenedor.

## 2. Identidade oficial

| Item | Valor |
|---|---|
| Nome visível | `LiveDock` |
| ApplicationId | `app.livedock.android` |
| Namespace | `app.livedock.android` |
| versionName inicial | `0.1.0-alpha.1` |
| versionCode inicial | `1` |
| minSdk | 31 (Android 12) |
| targetSdk / compileSdk | 34 / 35 |
| Assinatura oficial | chave do mantenedor; certificado fixado; APK v3 assinado e homologado |

O build debug usa `app.livedock.android.debug` e
`0.1.0-alpha.1-debug`. Ele é assinado com a chave debug do Android SDK e não é
um artefato de distribuição. Um build release produzido pelo Gradle é não
assinado; somente o APK assinado pelo mantenedor com `livedock-release` pode
ser identificado como release oficial.

## 3. Instalação

### 3.1 ADB

Pré-requisitos: `adb` instalado, depuração USB habilitada e autorização do
proprietário no dispositivo.

```bash
adb devices
scripts/install/install-apk.sh artifacts/livedock-app-0.1.0-alpha.1-release.apk
```

O script lê o package e a activity inicial do próprio APK. A instalação de
desenvolvimento usa o APK debug `app.livedock.android.debug`; ele não substitui
uma instalação oficial porque o applicationId é diferente.

### 3.2 Fontes desconhecidas

1. Transferir o APK por armazenamento local, cabo ou conexão direta.
2. Conferir o SHA-256 publicado com o arquivo recebido.
3. Permitir a instalação a partir do aplicativo usado para abrir o APK
   (navegador, gerenciador de arquivos ou mensageiro), conforme o fluxo do
   Android.
4. Instalar e abrir o LiveDock.
5. Revogar a permissão de fontes desconhecidas se ela não for mais necessária.

O Android pode exibir avisos adicionais, bloquear a instalação por política do
fabricante ou exigir confirmação de identidade do desenvolvedor. Esses controles
pertencem ao sistema operacional e não devem ser contornados.

### 3.3 Fluxo avançado de instalação

Em versões e dispositivos que aplicam a verificação de desenvolvedor, a
instalação de um app não registrado pode exigir o fluxo avançado do Android:
habilitar opções de desenvolvedor, reiniciar, reautenticar e aguardar o prazo
definido pelo sistema (atualmente documentado em cerca de um dia). O fluxo varia
por fabricante, país e versão do Android. O LiveDock não promete que esse fluxo
estará disponível em todos os aparelhos e não implementa mecanismo clandestino
de contorno.

Instalações por ADB para desenvolvimento e teste continuam sendo o caminho
controlado do projeto, mas também estão sujeitas a mudanças futuras do Android.

## 4. Verificação de desenvolvedor Google

### 4.1 Decisão

O LiveDock **não realizará** verificação de desenvolvedor no Android Developer
Console nesta fase. Não haverá:

- conta obrigatória no Android Developer Console;
- taxa anual paga ao Google;
- registro do package `app.livedock.android`;
- D-U-N-S, verificação de organização ou verificação de site;
- publicação na Google Play Store.

A decisão é compatível com um projeto pessoal, open source, self-hosted e sem
distribuição em massa. Ela pode ser revista pelo mantenedor se o projeto
passar a atingir um público amplo.

### 4.2 Limitações

A documentação oficial do Android informa que a verificação de desenvolvedor
passou a valer para o Brasil a partir de 30 de setembro de 2026, em lojas
participantes e dispositivos Android certificados, com rollout global previsto
para 2027. O comportamento exato depende do fabricante, da versão do Android, do
país e das políticas vigentes.

Consequências possíveis:

- instalação direta pode ser bloqueada ou exigir o fluxo avançado em dispositivos
  certificados;
- usuários podem precisar habilitar opções de desenvolvedor, reiniciar,
  reautenticar e aguardar um dia;
- políticas de fabricante, Play Protect, perfil de trabalho ou MDM podem impedir
  a instalação;
- ADB pode continuar disponível para desenvolvimento, mas não há garantia
  universal para versões futuras;
- o LiveDock pode não ser instalável em todos os aparelhos Android 12+.

O projeto não testou a verificação de desenvolvedor em dispositivo certificado e
não declara compatibilidade universal com políticas futuras do Android. Não há
promessa de contorno, espera artificial, modificação de configurações do sistema
ou instalação forçada. A ausência de registro Google **não é tratada como
bloqueador obrigatório do release**: a decisão é distribuir APK assinado
diretamente. O bloqueio, quando existir, é uma limitação do dispositivo/OS. A
auditoria independente permanece o gate anterior à distribuição pública.

### 4.3 Requisitos mínimos

- Android 12 / API 31 ou superior;
- arquitetura compatível com o dispositivo (o APK atual é universal, com
  bibliotecas AndroidX; o dispositivo de referência é ARM64);
- espaço livre para instalação;
- permissão de instalação concedida pelo usuário;
- conectividade de rede para o Server, quando usado em modo gerenciado;
- certificado HTTPS válido no Server para o modo gerenciado.

O aparelho de referência é o reference Android tablet com Android 12. Outros fabricantes,
versões e políticas não foram homologados. Uma build bem-sucedida não prova
funcionamento em dispositivo físico.

## 5. Atualizações pelo LiveDock Server

A Alpha.3C implementou o sistema localmente na branch
`agents/alpha-03c-app-updates`; ele ainda não foi integrado, implantado ou
homologado com uma atualização oficial assinada. O desenho completo, o modelo de
ameaças e as limitações estão em
[Android updates](../architecture/ANDROID-UPDATES.md). O sistema implementado
cumpre os requisitos abaixo:

- consentimento explícito do proprietário do dispositivo;
- opções **Atualizar agora** e **Mais tarde**, sem instalação silenciosa;
- download por HTTPS com validação de certificado;
- package configurado no Server (`LIVEDOCK_ANDROID_PACKAGE`, padrão
  `app.livedock.android`);
- identidade de assinatura do APK comparada pelo APP com o aplicativo já
  instalado;
- `versionCode` estritamente maior que o instalado;
- checksum SHA-256 calculado pelo Server e conferido pelo cliente;
- validação criptográfica definitiva pelo instalador Android; o Server confere
  somente estrutura, metadados e integridade e não certifica a origem;
- canal funcional `default`, com estrutura de banco preparada para canais futuros;
- nenhuma instalação forçada, agendada sem consentimento ou ativação remota;
- nenhuma atualização de um pacote antigo `net.homepanellite.app` para o novo
  pacote: a troca de applicationId é uma instalação independente.

O administrador é responsável por disponibilizar somente APKs de origem
confiável; a confirmação no upload não substitui validação técnica. O Server não
deve ser usado para contornar a verificação de desenvolvedor, as permissões do
Android ou a confirmação do usuário. Forks podem usar seu próprio package e
certificado. A atualização deve usar os
mecanismos suportados pelo sistema operacional e informar claramente quando a
instalação manual for necessária.

## 6. Integridade e transparência

Cada release oficial deve publicar:

- APK assinado;
- SHA-256 do APK;
- fingerprint SHA-256 do certificado, fixado em
  `docs/release/android-release-cert.sha256` e conferido pelo pipeline;
- `SHA256SUMS`;
- `SBOM.cdx.json` CycloneDX;
- metadados do artefato com package, versão, commit e status de assinatura;
- limitações e riscos conhecidos.

O usuário deve poder conferir os checksums e a assinatura antes de instalar. O
certificado público está versionado em
`docs/release/livedock-release-cert.pem`; a chave privada nunca será publicada.

Consulte [assinatura oficial](RELEASE-SIGNING.md),
[build Android](BUILD-ANDROID.md) e o
[relatório da Fase 07E](../audits/PHASE-07E-ANDROID-IDENTITY.md).
