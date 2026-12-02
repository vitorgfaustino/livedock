# Fase 03C — Estabilidade, watchdog e multistream

**Status:** implementação concluída; benchmark multistream finalizado. Retry do
soak de 30 min passou em CPU/memória/térmica, com ressalva de interação de UI;
falta repetir sem toques para um soak intocado.
**App:** `0.1.0-alpha.2`
**APK release-test:** 1.576.133 bytes, SHA-256
`8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71`

## 1. Escopo

Investigar a interrupção observada na Fase 03B, implementar watchdog de
progresso, restringir hooks de benchmark, proteger credenciais RTSP e adicionar
modo experimental de 1/2/3/4/6 câmeras. Sem alterar GMS/GSF, Android, firmware,
SELinux, Frigate/go2rtc, firewall ou network segments.

## 2. Revisão da interrupção anterior

A Fase 03B reproduziu um stream H.264 **2560×1440 codificado** por ~545 s
(8.203 frames no `c2.allwinner.avc.decoder`, ≈15,05 fps durante o vídeo
efetivo). Depois o stream parou de entregar frames:

- o player permaneceu em `buffering`, sem `onPlayerError`;
- não houve crash/ANR;
- o app não tinha watchdog de ausência de frames;
- a reconexão manual (Parar → Conectar) recuperou em ~1,3 s;
- não houve evidência de decoder bloqueado, SurfaceView destruída ou vazamento
  de memória; a origem (rede, go2rtc ou servidor) **não foi isolada**.

Conclusão: a causa definitiva não foi comprovada. O que ficou comprovado é a
**ausência de detecção de stall** no app, corrigida nesta fase.

## 3. Watchdog implementado

Constantes internas configuráveis:

| Parâmetro | Valor |
|---|---:|
| Intervalo de verificação | 2 s |
| Sem novos frames | 10 s |
| Buffering durante reprodução | 15 s |
| Timeout de conexão inicial | 30 s |
| Reset do backoff após estabilidade | 30 s |
| Backoff | 2 / 4 / 8 / 16 / 30 s |

Comportamento:

- só atua em foreground, com player ativo e sem parada solicitada;
- compara `renderedOutputBufferCount` para detectar progresso real;
- detecta buffering prolongado e timeout de conexão separado;
- registra `WATCHDOG: motivo state=... frameAge=... bufferingAge=...`;
- libera integralmente o player anterior antes de reconectar;
- impede reconexões concorrentes (`reconnectInProgress`/`reconnectRunnable`);
- mantém backoff até 30 s; reseta somente após 30 s de reprodução estável;
- não usa serviço permanente nem polling agressivo.

**Teste controlado:** um listener TCP local aceitava a conexão mas não respondia
RTSP. Após 30 s, o log registrou:

```text
WATCHDOG: buffering-30s state=2 frameAge=30761ms bufferingAge=30009ms
Reconexão 1 em 2s (watchdog:buffering-30s)
```

O player anterior foi liberado e a reconexão foi agendada. O teste valida o
watchdog de conexão/buffering; o watchdog de ausência de frames após primeiro
frame usa o mesmo caminho e timeout de 10 s e foi exercitado no soak de 2
câmeras (`no-new-frames -> 2s`).

## 4. Segurança dos hooks de benchmark

Os extras `benchmark_url` e `benchmark_auto_start` foram **removidos** do
`MainActivity`. Nenhum app externo consegue iniciar streams arbitrários por
Intent. O `MultiActivity` não tem filtros de Intent, é `exported=false` e só é
aberto pelo botão interno **Grade**; não aceita URLs por extra.

Os testes passam a usar a UI local. Não há serviço de benchmark exposto.

## 5. Credenciais RTSP

- Usuário e senha são cifrados com **AES-GCM**; a chave AES de 256 bits é gerada
  e permanece no **Android Keystore** (não exportável).
- O texto puro não é gravado em SharedPreferences.
- A URL é sanitizada antes de persistir; userinfo/query/fragment não são salvos.
- Se a URL contiver userinfo, ele é extraído para os campos de credencial e
  removido da URL exibida.
- Logs usam apenas `scheme://host:porta/<stream>`; nenhuma credencial é logada.
- Campos de senha usam `textPassword`.
- Endpoint de teste não tem autenticação; o caminho com autenticação real **não
  foi exercitado** nesta fase.
- `rtsps` não foi homologado; RTSP permanece em texto claro na rede local.

## 6. Ciclo de vida

- `releasePlayer()` remove listeners, libera o player e registra `STATS release`.
- `onStop`, `onDestroy`, parada manual e reconexão liberam o player anterior.
- No soak de 1440p da Fase 03B: PSS 34.033 kB com player → 27.361 kB após
  Parar → 24.217 kB após reconectar; decoder reinicializado em 63 ms.
- No soak de 2 câmeras da 03C: PSS 28.711 → 28.035 kB na primeira tentativa;
  28.881 → 30.989 kB no retry, caindo para 27.377 kB após Parar. Sem acúmulo de
  players.
- Não houve acúmulo de players; um único processo do app.

## 7. Modo multistream experimental

`MultiActivity` implementa:

- 6 células com `SurfaceView` independente;
- 1, 2, 3, 4 ou 6 URLs separadas por `;` ou `,`, uma por câmera;
- player, watchdog e reconexão independentes por slot;
- áudio desativado por player;
- inicialização escalonada de 700 ms;
- toque para maximizar uma câmera, liberando os demais players;
- retorno ao mosaico, recompondo os players liberados;
- liberação de slots invisíveis;
- layout horizontal;
- logs `MSTATS` por slot, sem URL.

O modo foi compilado e incluído no APK. Resultados:

- 2 câmeras H.264: funcionou; CPU 29,4%, PSS 24,2 MiB, 6 FPS, 0 drops;
- 3 câmeras H.264: funcionou; CPU 46,3% (acima da meta de 35%);
- 4ª câmera (H.265 704×480): falhou com `ERROR_CODE_IO_UNSPECIFIED` antes do
  primeiro frame; 4 H.264 distintos não estavam disponíveis. **4 câmeras não
  homologado**;
- 6 câmeras: não testado;
- melhor cenário dentro da meta: **2 câmeras**;
- maximizar/restaurar funcionou, com liberação e recriação dos demais slots.

**Não reproduzir o mesmo endpoint múltiplas vezes** foi respeitado.

Bugs encontrados e corrigidos:

- `GridLayout` lançava `row/column indices exceed count` ao iniciar/maximizar;
  a ordem de reset dos `LayoutParams` foi corrigida;
- o backoff de um slot era resetado a cada reconexão (`startInternal` chamava
  `resetMetrics`), gerando loop de 2 s; agora o reset preserva tentativas até
  30 s de estabilidade. Reteste com C4 H.265 mostrou falhas em 2 → 4 → 8 → 16 s,
  confirmando a progressão sem laço de 2 s (próximo passo: 30 s).

Soak de 30 min com 2 câmeras — primeira tentativa (90 janelas de 20 s):

- CPU média 22,4% (inclui indisponibilidade), pico 32,1%, ~28–29% durante
  reprodução; PSS 28,7 → 28,0 MB; 61,2/57,4 °C; sem throttling;
- ~9 min de indisponibilidade externa simultânea nas duas câmeras
  (`ConnectException`), 20 erros e 20 reconexões por câmera;
- watchdog reconectou com backoff 30 s e recuperou sozinho; após o retorno,
  ~13 min estáveis a 6 FPS, com 0 drops em C1 e 3 em C2;
- o reset do backoff só ocorreu após 30 s estável (`backoff resetado após 30s
  estável` em C1/C2), como projetado;
- **não homologado como 30 min contínuo**, pois 72,5% do tempo teve vídeo.

Soak de 30 min — retry (90 janelas de 20 s):

- CPU média 29,1%, pico 33,9%, ~28–30% durante reprodução; dentro da meta <35%;
- PSS 28,9 → 31,0 MB antes de parar, 27,4 MB após liberar os players;
  MemAvailable 2,26 GiB no início e 2,31 GiB após parar; sem throttling;
- temperaturas máximas 65,7/60,5 °C (CPU/GPU), bateria 34,6 °C;
- 0 drops, 0 erros e 0 reconexões em C1/C2 na janela;
- a cerca de 18,7 min do início, houve uma sequência de maximizar/restaurar
  (quatro eventos, compatível com toque externo/phantom touch), que liberou e
  recriou os players sem erro; os streams voltaram a 6 FPS em ~1 s;
- **válido para estabilidade com interação, não como 30 min intocado**; repetir
  com o tablet isolado para fechar essa ressalva.

## 8. Dependências e riscos

| Dependência | Fixada | Última estável | Situação |
|---|---|---|---|
| Media3 | 1.4.1 | 1.11.1 | não atualizada; exige regressão de RTSP/codecs |
| AppCompat | 1.7.0 | 1.8.0 | não atualizada |
| Kotlin | 1.9.24 | 2.4.21 | não atualizada |
| AGP | 8.5.2 | 9.5.2 | não atualizado |
| Gradle | 8.7 | — | wrapper mantido |

Não foi feita auditoria de CVEs; a tabela registra disponibilidade. Atualizar
Media3, Kotlin, AGP e Gradle no mesmo ciclo aumentaria o risco. Se uma correção
de RTSP exigir atualização do Media3, ela deve ser isolada e revalidada com
1/2/4 streams, 720p, 1440p e soak.

## 9. Limitações

- A causa da parada da Fase 03B não foi provada.
- O watchdog de ausência de frames foi exercitado na primeira tentativa do
  soak, quando as duas câmeras pararam de entregar frames: registrou
  `no-new-frames -> 2s` e reconectou. O timeout de buffering de 15 s também foi
  exercitado na recuperação. O teste controlado cobriu conexão sem RTSP.
- Credenciais autenticadas não foram testadas ponta a ponta.
- `rtsps` não homologado.
- MultiActivity: 2 câmeras H.264 OK; 3 fora da meta de CPU; 4/6 não homologados.
- Após conectar a grade, o campo de URL pode manter o foco e o teclado pode
  cobrir parte da grade; não foi alterado depois do build homologado.
  Recomendação para o próximo build: limpar foco e ocultar o IME ao iniciar a
  reprodução.
- APK assinado com chave debug para teste local.
