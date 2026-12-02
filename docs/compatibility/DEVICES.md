# LiveDock APP: matriz de compatibilidade de dispositivos

**Status da Fase 01D:** aprovada com ressalvas. **Fase 01E aprovada com
ressalvas em 25/11/2026, aguardando merge em `develop`.**

Esta matriz registra apenas dispositivos efetivamente testados. Ela é
extensível por contribuições futuras e não declara compatibilidade de aparelhos
não medidos.

Leia antes:

- [Desempenho e dimensionamento](../android/PERFORMANCE.md);
- [Estado atual do Android](../android/CURRENT-STATUS.md);
- [Compatibilidade RTSP](../android/RTSP-COMPATIBILITY.md).

## Como interpretar

- **Homologação oficial:** teste executado pelo projeto, com metodologia
  registrada e evidência sanitizada. Ainda assim, vale para a combinação de
  aparelho, APK, codec e configuração indicada.
- **Teste interno:** resultado do projeto, mas sem cobertura ou duração
  suficiente para homologação.
- **Relato comunitário:** resultado enviado por terceiros, revisado apenas
  quanto ao formato e à sanitização; não verificado pelo projeto.
- **Não verificado:** informação sem evidência reproduzível.

Capacidade máxima observada não é recomendação operacional. A recomendação
considera CPU, memória, temperatura e duração.

**CPU:** 100% significa um núcleo saturado. O reference Android tablet tem quatro núcleos,
portanto 100% de um núcleo equivale matematicamente a 25% da capacidade
agregada nominal. Essa conversão não representa disponibilidade real de CPU nem
consumo total do sistema; decoders, drivers, frequência e temperatura podem
limitar a capacidade independentemente do percentual.

## Dispositivos testados

### reference Android tablet (referência)

| Campo | Valor |
|---|---|
| Fabricante | reference Android tablet |
| Modelo | reference Android tablet |
| Revisão de hardware | referência |
| SoC | Allwinner A133 |
| CPU | 4x ARM Cortex-A53, ARM64 |
| GPU | Imagination PowerVR GE8300 |
| RAM | 4 GB nominal (3.879.688 kB visíveis) |
| Armazenamento | 64 GB nominal, `/data` F2FS |
| Android | 12 / API 31 |
| Kernel | Linux 5.4.161 |
| Tela | 1280 x 800, 180 dpi |
| LiveDock | `0.1.0-alpha.2` (versionCode 2) |
| APK | release-test 1.602.189 bytes; matriz medida em `281f27cc...`; APK final instalado em `b1a790ec...`; 357 entradas idênticas, **não binariamente idêntico** |
| Assinatura | Android Debug (somente teste) |
| Codec testado | H.264/AVC Main 8 bits; H.265/HEVC Main 8 bits |
| Decoder | `c2.allwinner.avc.decoder`; `c2.allwinner.hevc.decoder` (hardware/vendor) |
| Áudio | desativado |
| Transporte | RTSP, RTP intercalado em TCP |
| Origem | fixtures sintéticas locais; nenhuma câmera de produção |
| Data | 25/11/2026 |
| Referência | `reports/phase01d/benchmarks/summary.csv` e `docs/audits/PHASE-01D-PERFORMANCE.md` |

#### Resultados por cenário

| Cenário | Resolução / FPS / bitrate | Máximo simultâneo observado | Recomendado | Duração | Resultado | Limitações |
|---|---|---|---:|---:|---|---|
| H.264, grade | 1280x720 / 6 FPS / ~798 kbps | 6 | 2 (meta de CPU); 4 com ressalva | 120 s e 10 min | **VALIDATED** para 2 e 4; **FUNCTIONAL** para 6 (máximo observado e testado, não limite físico) | 4 cams: 0 drops no curto, 2 no soak, 0 erros/reconexões. 6 cams: 0 drops no curto, 13 no soak, 0 erros/reconexões; 82–84% de um núcleo, 70,1 °C e PSS 31,4→37,5 MiB; elevação não é vazamento comprovado |
| H.264, grade | 640x360 / 6 FPS / ~237 kbps | 6 | 6 em grade 3x2, candidato após homologação prolongada | 120 s | **FUNCTIONAL** | Uma execução; 2 frames descartados em 6 streams; sem soak de 30 min |
| H.264, tela cheia | 1920x1080 / 6 FPS / ~1.138 kbps | 1 | 1 | 120 s | **FUNCTIONAL** | Uma execução |
| H.264, tela cheia | 1280x720 / 15 FPS | 1 | 1 | 120 s | **FUNCTIONAL** | Uma execução; 1 frame descartado |
| H.264, tela cheia | 1280x720 / 25 FPS | 1 | 1 | 120 s | **FUNCTIONAL** | Uma execução |
| H.265, tela cheia | 854x480 / 6 FPS / ~300 kbps | 1 | 1 | 90 s | **FUNCTIONAL** | Fixture local; câmera real não homologada |
| H.265, tela cheia | 1280x720 / 6 FPS / ~600 kbps | 1 | 1 | 90 s | **FUNCTIONAL** | 3 frames descartados; fixture local |
| H.264 + H.265, grade | 3x 720p6 H.264 + 1x 720p6 HEVC | 4 | 3 H.264 + 1 HEVC | 120 s | **FUNCTIONAL** | Uma execução; misto não repetido |
| H.264, maximizar/restaurar | 4x 720p6 | 4 | 4 | 3 ciclos | **FUNCTIONAL** | Pico de restauração de 71–86% de um núcleo |
| H.264, maximizar/restaurar | 6x 720p6 | 6 | 6 com ressalva | 2 ciclos | **FUNCTIONAL** | Pico de 104–127% de um núcleo; sem falha de alocação |
| H.264, maximizar/restaurar 01E | 2x/4x 720p6 | 2 e 4 | 2 e 4 | 3 + 3 ciclos | **PASS** | 0 drops/erros; picos 48,9–52,9% e 66,5–69,8%; 6 não executado |
| H.264, soak 30 min | 2x 720p6 | 2 | 2, referência operacional | 1.799,3 s intocado | **VALIDATED** | 4 drops/22.265 acumulados (0,018%); 0 erros/reconexões; PSS 24,0→27,7 MiB; 53,8 °C |
| H.264, soak 30 min | 4x 720p6 | 4 | 4 com monitoramento | 1.801,0 s intocado | **VALIDATED com ressalva de memória** | 5 drops/44.600 acumulados (0,011%); 0 erros/reconexões; PSS 30,9→36,1 MiB, pico 43,3; 66,1 °C |
| H.264, soak 30 min | 6x 360p6 | 6 | não recomendado contínuo | 1.799,6 s intocado | **FUNCTIONAL** | 16 drops/66.861 acumulados (0,024%); 0 erros/reconexões; PSS 31,1→44,5 MiB, pico 51,7; 67,3 °C |
| H.264, soak 30 min | 6x 720p6 | 6 | não recomendado contínuo | não executado | **NOT TESTED** | Máximo observado em 10 min; soak de 30 min deliberadamente omitido |

#### Limitações do dispositivo

- Não há homologação de 4x/6x 1080p, 8/9/12 streams, H.265 Main10, áudio, UDP,
  Wi-Fi real, VPN ou conexão remota.
- 2x 720p6 foi VALIDATED em soak de 30 min.
- 4x 720p6 foi VALIDATED em soak de 30 min, com ressalva de memória.
- 6x 360p6 foi FUNCTIONAL em soak de 30 min; a elevação de PSS e a temperatura
  impedem recomendação contínua até nova investigação.
- 6x 720p6 é o máximo observado em 10 min, não um limite físico, e não foi
  submetido a soak de 30 min por decisão de segurança/energia.
- O LiveDock Server não compõe mosaicos, não transcodifica e não gera Birdseye
  no MVP. Uma origem externa que já forneça mosaico pode ser cadastrada quando
  compatível; Frigate Birdseye é uma origem externa opcional.
- A Fase 01E executou soaks de 30 min com 2x720p6, 4x720p6 e 6x360p6; os
  resultados estão acima. Os contadores de frames incluem o aquecimento de
  60 s e a conexão inicial; a taxa usa `drops / rendered` sobre esse acumulado.
  A duração efetiva de 1.799–1.801 s tem tolerância de ±1 s sobre 1800 s.
  Um soak de 30 min não garante operação 24/7.
- A falha histórica de H.265 com uma câmera real não foi reproduzida nem
  encerrada. A fixture Main 8 bits funcionou via RTSP/TCP.
- O H.265 por relay MediaMTX a partir de MP4 em loop não foi uma fixture válida
  nesta fase: até o FFmpeg do host perdeu referências. Não use esse resultado
  para concluir incompatibilidade.
- O APK medido (`281f27cc...`) e o APK final (`b1a790ec...`) não são
  binariamente idênticos: as 357 entradas são idênticas, mas o bloco de
  assinatura/empacotamento difere. A Fase 01E reutilizou o APK final `b1a790ec...`.
- A reprodução individual e a recriação de Activity foram testadas em pacote
  debug isolado `net.homepanellite.app.phase01e`; o pacote principal não teve
  dados sobrescritos.
- E06 (perda real de Wi-Fi do cliente) ficou BLOCKED: o tablet não tinha rota
  bidirecional para a estação de teste e o `adb reverse` é USB/loopback.
- E07 (H.265 real) ficou NOT TESTED: nenhuma origem real autorizada foi
  disponibilizada.
- O aplicativo usa a assinatura debug. Isso é apropriado somente para testes.
- Os resultados não são requisito universal de CPU, RAM ou rede para outros
  aparelhos.

## Modelo para contribuições comunitárias

Envie um relato em issue ou pull request com os campos abaixo. Use apenas dados
sanitizados. Não envie endereços de câmera, URLs RTSP reais, credenciais, IPs,
números de série, MACs, SSIDs ou informações pessoais.

```text
Tipo de evidência: homologação oficial | teste interno | relato comunitário | não verificado
Fabricante:
Modelo:
Revisão de hardware:
SoC:
CPU:
GPU:
RAM:
Android / API:
Resolução e densidade da tela:
Versão do LiveDock / versionCode:
SHA-256 do APK (se conhecido):
Codec:
Perfil / nível:
Decoder (nome exibido em MediaCodecList):
Resolução do stream:
FPS:
Bitrate médio:
GOP / keyframe (se conhecido):
Áudio: sim/não
Transporte: TCP/UDP
Quantidade de streams simultâneos:
Duração do teste:
Aquecimento:
Método de medição de CPU:
CPU média / pico:
PSS / RSS:
Temperatura (sensor e valores):
Frames renderizados / descartados:
Reconexões / erros:
Resultado: VALIDATED | FUNCTIONAL | DEGRADED | UNSUPPORTED | BLOCKED
Limitações:
Data:
Referência da evidência (link ou anexo sanitizado):
```

### Regras para submissão

1. Remova host, path, usuário, senha, query e fragment das URLs. Prefira
   `rtsp://127.0.0.1:8554/<stream>` ou placeholders.
2. Remova números de série, IMEI, MAC, SSID, IP público/privado e contas.
3. Não anexe capturas com imagem de câmera real ou dados de terceiros.
4. Informe o método de CPU e a duração. “Funcionou” sem números não é
   homologação.
5. Diferencie teste curto de operação prolongada.
6. Informe o SHA-256 do APK e a versão; um resultado de outro build não é
   automaticamente aplicável.
7. O projeto pode solicitar reprodução antes de promover um relato a
   homologação.

## Dispositivos não testados

Não há linhas para outros tablets, smartphones, TV Boxes ou Android TVs. A
ausência não significa incompatibilidade; significa ausência de evidência.
