# Sanitização das evidências — Fase 01

As evidências brutas foram coletadas localmente e sanitizadas antes de serem
mantidas no workspace. Nenhum dado foi publicado externamente.

## Removido ou substituído

| Dado | Onde aparecia | Substituto |
|---|---|---|
| Número de série do tablet | `01-adb-devices.txt`, `03-getprop-all.txt`, `09-slot-e-boot.txt` | `<SERIAL_REDIGIDO>` |
| Nome do usuário principal | `45-usuarios.txt` | `<USUARIO_REDIGIDO>` |
| Conta Google (e-mail) | `72-contas.txt` | `<CONTA_REDIGIDA>` |
| Domínio pessoal de câmeras | `47-dumpsys-package.txt` | `<DOMINIO_REDIGIDO>` |
| Histórico e visibilidade da conta | `72-contas.txt` | arquivo reduzido a contagem/tipo |

O arquivo `72-contas.txt` foi reescrito com apenas:

```text
Contas registradas: 1
Tipo: com.google
Identificador: <REDIGIDO>
Sessoes ativas: 0
Historico/visibilidade: omitidos
```

## Não coletado

- Senhas, tokens, cookies ou chaves.
- SSID, IP, MAC ou configuração de Wi-Fi.
- Conteúdo de mensagens, fotos, contatos ou arquivos pessoais.
- Capturas de tela.
- Número de série em documentos Markdown.

## O que permanece

- Nomes de pacotes, versões, UIDs, caminhos de APK e flags.
- Assinaturas digitais de APK (hashes públicos de certificados).
- Propriedades do sistema, serviços, processos, PSS/RSS e temperatura.
- Logs de erro do Android sem conteúdo de conta.

## Verificação

A verificação foi feita com os valores originais no momento da sanitização e
repetida após as substituições. Resultado: nenhuma ocorrência dos identificadores
originais nos arquivos mantidos.

## Limitação

A sanitização é textual e foi aplicada aos arquivos listados. O dump completo de
pacotes (`47-dumpsys-package.txt`) contém metadados de apps, não credenciais. Se
novos arquivos forem adicionados, repetir a verificação antes de armazenar.
