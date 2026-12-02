# Plano de identidade definitiva do Android

Status: **identidade implementada na Fase 07E; certificado oficial validado e
fixado; APK oficial assinado e homologado com ressalvas, aguardando merge**. O
applicationId, o namespace e os identificadores de armazenamento LiveDock foram
adotados no novo aplicativo. A chave de release foi gerada manualmente pelo
proprietário e o certificado público foi versionado; o Keystore privado não foi
acessado. Nenhum APK foi publicado. A conta de verificação de desenvolvedor
Google não foi criada por decisão do proprietário.

## 1. Estado anterior e resultado

| Item | Antes da 07E | Depois da 07E |
|---|---|---|
| applicationId | `net.homepanellite.app` | `app.livedock.android` |
| namespace | `net.homepanellite.app` | `app.livedock.android` |
| versionCode | `2` | `1` (novo pacote) |
| versionName | `0.1.0-alpha.2` | `0.1.0-alpha.1` |
| Banco Standalone | `camdeck_standalone.db` | `livedock_standalone.db` |
| Preferências | `homepanel`, `homepanel_credentials`, `camdeck_managed_v1`, `camdeck_managed_selection_v1` | `livedock`, `livedock_credentials`, `livedock_managed_v1`, `livedock_managed_selection_v1` |
| Aliases do Keystore | `homepanel_rtsp_credentials_by_source_v1`, `camdeck_standalone_catalog_v1`, `camdeck_managed_v1` | `livedock_rtsp_credentials_by_source_v1`, `livedock_standalone_catalog_v1`, `livedock_managed_v1` |
| AAD | `camdeck:standalone:*`, `camdeck:managed:*` | `livedock:standalone:*`, `livedock:managed:*` |
| Assinatura release-test | chave debug | release Gradle não assinada; APK oficial assinado v3 e homologado |
| minSdk / targetSdk / compileSdk | 31 / 34 / 35 | 31 / 34 / 35 |

O versionCode menor é intencional: o novo applicationId é um aplicativo Android
diferente, sem distribuição oficial anterior. A comparação de versionCode entre
pacotes distintos não representa downgrade.

## 2. Identidade adotada

- applicationId: `app.livedock.android`
- namespace Kotlin/Java: `app.livedock.android`
- nome visível: `LiveDock`
- versionName: `0.1.0-alpha.1`
- versionCode: `1`
- build debug: `app.livedock.android.debug`, versionName
  `0.1.0-alpha.1-debug`, assinatura debug, sem distribuição
- release Gradle: não assinada
- assinatura oficial: chave de release separada da chave debug

O applicationId não contém dados pessoais, nomes de câmeras, localização ou
identificadores de ambiente. A escolha de `app.livedock.android` foi aprovada
pelo proprietário na Fase 07E.

## 3. Assinatura oficial

Parâmetros aprovados:

| Item | Valor |
|---|---|
| Keystore | `livedock-release.jks` |
| Formato | JKS |
| Alias | `livedock-release` |
| Algoritmo | RSA |
| Tamanho | 4096 bits |
| Validade | aproximadamente 50 anos |
| Titularidade | pessoa física |
| Diretório externo | `$HOME/livedock-signing/` |

A chave privada foi gerada manualmente pelo proprietário; o OpenCode não a
gerou nem a acessou. O procedimento completo, incluindo geração interativa,
exportação do certificado público, fingerprint, backup criptografado, teste de
recuperação e password manager, está em
[RELEASE-SIGNING.md](../development/RELEASE-SIGNING.md).

O Gradle não possui `signingConfig` de release. A ausência da chave oficial
impede a assinatura e não existe fallback para a chave debug. O pipeline local
executa `zipalign` e `apksigner` em terminal independente, verifica assinatura
v2/v3, package, versão e certificado, exige o fingerprint esperado em
`docs/release/android-release-cert.sha256` para o pacote oficial, e gera SBOM,
metadados e `SHA256SUMS`.

O certificado público está versionado em
`docs/release/livedock-release-cert.pem`, e o fingerprint em
`docs/release/android-release-cert.sha256`. A chave privada nunca será
versionada, enviada ao OpenCode, runner de CI, GitHub Actions ou LiveDock Server.

## 4. Impacto da mudança

- O novo applicationId cria uma instalação Android separada; o Android não
  permite atualizar `net.homepanellite.app` com o novo pacote.
- O novo aplicativo não acessa o banco, as preferências, os aliases do Keystore,
  as chaves ou as sessões do pacote antigo. O sandbox do Android impede esse
  acesso sem root, e o projeto não tenta contorná-lo.
- O catálogo Standalone precisa ser cadastrado novamente no novo aplicativo.
- O modo Gerenciado exige novo login no LiveDock Server e novo registro de
  dispositivo. O registro antigo permanece no Server até ser revogado pelo
  proprietário; o Server não foi alterado.
- A instalação antiga não é desinstalada nem tem os dados apagados por esta fase.
- A chave debug do SDK não pode ser promovida a chave de produção.
- O novo pacote não recebe atualização in-place do pacote antigo. Atualizações
  futuras do novo pacote exigem o mesmo applicationId e a mesma chave oficial.

## 5. Migração de dados

Não foi implementado um sistema complexo de migração entre packages nesta fase,
porque não existem usuários públicos. Também não foi tentado acesso direto aos
dados privados ou às chaves criptográficas do pacote antigo.

Procedimento esperado para o proprietário, em atividade autorizada:

1. Preservar a instalação antiga e seus dados; não desinstalar sem autorização.
2. Instalar o novo APK assinado com a chave oficial.
3. Conectar novamente ao LiveDock Server e registrar um novo dispositivo.
4. Revogar, no Server, o dispositivo antigo quando não for mais necessário.
5. Recadastrar as câmeras Standalone no novo pacote.
6. Manter o pacote antigo disponível para consulta até a confirmação de que o
   novo aplicativo atende ao uso real.
7. Só desinstalar o pacote antigo após backup e decisão explícita do
   proprietário.

Um export/import criptografado entre packages não faz parte da Fase 07E. Se for
necessário no futuro, exige formato versionado, proteção de credenciais,
validação de origem e uma fase própria.

## 6. Verificação de desenvolvedor Android

### Decisão

O LiveDock não realizará verificação de desenvolvedor no Android Developer
Console nesta fase. Não haverá conta obrigatória, taxa anual ao Google, registro
do package `app.livedock.android`, D-U-N-S ou publicação na Google Play Store.

A decisão foi registrada na
[política de distribuição](../development/ANDROID-DISTRIBUTION.md).

### Limitações

A documentação oficial informa que, a partir de **30 de setembro de 2026**, a
verificação de desenvolvedor passou a valer para o Brasil, Indonésia, Singapura
e Tailândia, em lojas participantes e dispositivos Android certificados. O
rollout global está previsto para 2027.

Pontos aplicáveis:

- instalações via ADB continuam disponíveis para desenvolvimento e teste no
  escopo atual, mas não há garantia universal para versões futuras;
- dispositivos certificados podem exigir o fluxo avançado para instalar um app
  não registrado: aviso, modo desenvolvedor, reinício, reautenticação e espera de
  aproximadamente um dia;
- fabricantes, perfis de trabalho, MDM e Play Protect podem impor restrições
  adicionais;
- o LiveDock não deve contornar essas proteções;
- a decisão pode ser revista se o projeto passar a ter distribuição ampla.

Referências oficiais:

- https://developer.android.com/developer-verification/guides
- https://developer.android.com/developer-verification/guides/faq
- https://developer.android.com/studio/publish/app-signing
- https://developer.android.com/studio/command-line/apksigner

A verificação de identidade, o registro de package e a geração da chave oficial
são decisões do proprietário. Nenhum agente deve executar esses passos sem
autorização específica.

## 7. Rollback

- A instalação antiga `net.homepanellite.app` permanece intacta e pode ser usada
  enquanto o novo pacote é validado.
- O novo aplicativo pode ser removido sem afetar o pacote antigo.
- A branch `agents/phase-07e-android-release-identity` pode ser descartada antes
  do merge; nenhum APK ou chave oficial depende dela.
- Depois da primeira release oficial, a reversão para uma versão anterior do
  novo pacote exige a mesma chave e não pode ser feita com uma chave diferente
  sem perder a possibilidade de atualização in-place.
