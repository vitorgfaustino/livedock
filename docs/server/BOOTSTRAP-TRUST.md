# Confiança e verificação do LiveDock

[English](BOOTSTRAP-TRUST.en.md)

Este documento separa três coisas que costumam ser confundidas: confiança
inicial na distribuição oficial, verificação de integridade do instalador e
verificação criptográfica das releases.

## 1. As três camadas

| Camada | O que responde | Como é feita hoje |
|---|---|---|
| Confiança inicial | "Este pacote veio mesmo do projeto LiveDock?" | Release oficial na conta `vitorgfaustino`, servida por HTTPS. **Sem autenticação independente do próprio instalador na BETA.1.** |
| Integridade do instalador | "O arquivo foi corrompido ou trocado durante o download?" | SHA-256 do `SHA256SUMS` do bootstrap, conferido contra o valor registrado neste documento e na [release](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.1). |
| Criptografia das releases | "O conteúdo da release é autêntico e não foi alterado?" | Assinatura Ed25519 do manifesto, chave `livedock-server-release-2026`, fingerprint `531aec84e485c6b7b5642278c094c40d2cf1c37069a27db3e7a9456dfaaa8f83`, verificada pelo instalador com a chave pública incluída no bootstrap. |

**Importante:** um checksum obtido no mesmo canal do arquivo (a própria página
da release, este repositório ou o GitHub) confirma integridade de transporte,
mas não constitui autenticação independente. Ele não protege contra um
comprometimento da conta que publica os dois.

## 2. Referências de integridade do bootstrap

Release: https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.1

| Arquitetura | Pacote | SHA-256 do `SHA256SUMS` | SHA-256 do pacote (transporte) |
|---|---|---|---|
| AMD64 | `livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz` | `f6ce353087affd59c206eefa1a51611cc5626c28b4af94bacb5823bc9e16af81` | `0408eefb342cb686c07317cd85509b7e1a39cf02cb884295981b9391c20fb717` |
| ARM64 | `livedock-bootstrap-arm64-0.1.0-beta.1.tar.gz` | `5202ff020409a5af013a4411b753038b40864b2867f04884174dc1f395d4043c` | `c711cb015b0e10cbb55a3997be87268622704011840546de690657e3aca159e1` |

O valor de referência é sempre o SHA-256 do arquivo `SHA256SUMS` dentro do
pacote. O SHA-256 do `.tar.gz` serve apenas para conferir o transporte; após a
extração, é o `SHA256SUMS` verificado que autentica todos os binários, scripts e
âncoras de confiança.

## 3. Procedimento

```bash
curl -fLO https://github.com/vitorgfaustino/livedock/releases/download/v0.1.0-beta.1/livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz
tar -xzf livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz
cd livedock-bootstrap-amd64-0.1.0-beta.1

export BOOTSTRAP_SHA256="f6ce353087affd59c206eefa1a51611cc5626c28b4af94bacb5823bc9e16af81"
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict &&
  sha256sum --check --strict SHA256SUMS
```

As duas verificações precisam passar. Se qualquer linha falhar, não execute o
instalador.

Depois de provisionar o bootstrap em `/usr/local/lib/livedock-bootstrap` com
root e sem escrita de grupo, o instalador faz a verificação criptográfica da
release:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1
```

Ele confere a assinatura Ed25519 do manifesto, o `key_id`, o fingerprint fixado,
a lista de revogação, cada hash assinado, o inventário nativo, a arquitetura e o
registro de homologação antes de preparar qualquer arquivo.

## 4. Limitação conhecida da BETA.1

O projeto ainda não publica um canal público e independente para o digest do
bootstrap. Enquanto isso não existe, a confiança inicial no instalador depende da
conta oficial que publica a release. Este documento registra os valores para
detectar corrupção e divergência, com a ressalva explícita de que a leitura é do
mesmo canal.

## 5. Proposta de correção (não implementada)

A solução mínima e compatível com a política atual é assinar um manifesto do
bootstrap com a chave Ed25519 oficial já usada nas releases:

```text
livedock-bootstrap-<arch>-<version>.tar.gz
bootstrap-manifest.json          # arquitetura, versão, SHA-256 do pacote e do SHA256SUMS
bootstrap-manifest.json.ed25519.sig
```

O instalador passaria a verificar esse manifesto com a chave pública já
embarcada antes de confiar no pacote, eliminando a dependência de um digest
fornecido à parte. Isso exige:

1. uma etapa de assinatura offline pelo mantenedor a cada bootstrap publicado;
2. alteração no `livedock-install` para validar o manifesto antes da extração;
3. atualização desta política e dos testes de segurança.

Nada disso foi implementado nesta atividade. Até a aprovação, o procedimento das
seções 2 e 3 é o disponível.
