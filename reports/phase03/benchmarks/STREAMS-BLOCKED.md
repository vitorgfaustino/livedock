# Benchmark de streams — estado dos endpoints

**Status:** 1, 2 e 3 câmeras H.264 medidos; 4ª câmera H.265 falhou; retry do
soak de 2 câmeras passou em CPU/memória, com interação de UI.

## Validado

- Substream H.264 1280×720, decoder `c2.allwinner.avc.decoder` (HW/vendor):
  CPU 17,6% em 120 s, PSS 21,0 MiB, 6 FPS, 0 drops.
- Duas câmeras H.264 (1280×720 + 640×360): CPU 29,4%, PSS 24,2 MiB, 0 drops.
- Três câmeras H.264 (1280×720 + 640×360 + 1280×720): CPU 46,3%, 0 drops,
  acima da meta de 35%.
- Watchdog de conexão/buffering e reconexão com backoff.
- Soak de 30 min em 2 câmeras: primeira tentativa com indisponibilidade externa
  de ~9 min (`ConnectException`); retry com 29,1% CPU, PSS 31,0 MB, 0
  erros/reconexões, mas com interação de maximizar/restaurar.

## Bloqueado

1. Quarta câmera H.264 distinta: não existe endpoint disponível; os dois
   restantes são H.265 704×480.
2. H.265: o decoder de hardware inicializa, mas o stream falha com
   `ERROR_CODE_IO_UNSPECIFIED` antes do primeiro frame; houve SIGSEGV no HAL de
   mídia do vendor em tentativas anteriores.
3. Seis câmeras: sem endpoints H.264 suficientes e 4 câmeras não homologadas.
4. Soak de 30 min intocado: repetir sem toques/IME e sem queda externa.
5. H.264 1080p e Birdseye: não fornecidos/testados.

## O que é necessário

Para cada cenário:

- URL RTSP do restream go2rtc/Frigate (não da câmera diretamente);
- codec esperado (H.264/H.265/MJPEG);
- resolução e FPS esperados;
- transporte desejado (TCP/UDP);
- se é Birdseye ou stream individual.

As URLs devem ser fornecidas por canal local e **não** gravadas no repositório.
Se houver credenciais, usar um usuário de teste. Nenhuma varredura de rede foi
feita e nenhuma configuração de Frigate/go2rtc foi alterada.
