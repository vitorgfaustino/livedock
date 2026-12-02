#!/usr/bin/env python3
"""Minimal HEVC RTSP/RTP-TCP fixture server for CamDeck Phase 01D benchmarks.

Test tooling, not part of the app. Serves one pre-encoded HEVC Annex B file,
starting at the first access unit (VPS/SPS/PPS + IDR). Loopback only. Each NAL
is carried in one RTP packet; RTP-over-TCP interleaving permits packets larger
than the Ethernet MTU. Fixtures above 720p may exceed the 16-bit interleaved
length and are not supported by this tool.
"""

import argparse
import base64
import os
import random
import re
import select
import socket
import struct
import sys
import time

MTU_PAYLOAD = 1400
RTP_PT = 96
CLOCK = 90000


def log(path, message):
    line = f"{time.time():.3f} {message}"
    print(line, flush=True)
    if path:
        with open(path, "a", encoding="utf-8") as fh:
            fh.write(line + "\n")


def split_annexb(data):
    nals = []
    i = 0
    starts = []
    n = len(data)
    while i < n - 3:
        if data[i] == 0 and data[i + 1] == 0:
            if data[i + 2] == 1:
                starts.append((i, 3))
                i += 3
                continue
            if i < n - 4 and data[i + 2] == 0 and data[i + 3] == 1:
                starts.append((i, 4))
                i += 4
                continue
        i += 1
    for idx, (pos, sc) in enumerate(starts):
        begin = pos + sc
        end = starts[idx + 1][0] if idx + 1 < len(starts) else n
        if end > begin:
            nals.append(data[begin:end])
    return nals


def nal_type(nal):
    return (nal[0] >> 1) & 0x3F


def build_access_units(nals):
    aus = []
    current = []
    for nal in nals:
        if nal_type(nal) == 35:  # AUD
            if current:
                aus.append(current)
            current = []
            continue
        if nal_type(nal) in (36, 37, 38, 39):  # EOS/EOB/filler
            continue
        current.append(nal)
    if current:
        aus.append(current)
    return aus


def parameter_sets(aus):
    vps = sps = pps = None
    for au in aus:
        for nal in au:
            t = nal_type(nal)
            if t == 32 and vps is None:
                vps = nal
            elif t == 33 and sps is None:
                sps = nal
            elif t == 34 and pps is None:
                pps = nal
    return vps, sps, pps


class RtpSender:
    def __init__(self, sock, channel, fps):
        self.sock = sock
        self.channel = channel
        self.fps = fps
        self.seq = random.randint(0, 0xFFFF)
        self.ts = random.randint(0, 0xFFFFFFFF)
        self.ssrc = random.randint(1, 0xFFFFFFFF)
        self.frame_index = 0
        self.packet_count = 0
        self.octet_count = 0

    def _packet(self, payload, marker, ts):
        header = struct.pack(
            "!BBHII",
            0x80,
            (0x80 if marker else 0x00) | RTP_PT,
            self.seq & 0xFFFF,
            ts & 0xFFFFFFFF,
            self.ssrc,
        )
        self.seq = (self.seq + 1) & 0xFFFF
        self.packet_count += 1
        self.octet_count += len(payload)
        return header + payload

    def send_au(self, au):
        packets = []
        ts = self.ts
        for idx, nal in enumerate(au):
            last_nal = idx == len(au) - 1
            if len(nal) > 65500:
                raise ValueError("NAL too large for one interleaved RTP packet")
            packets.append(self._packet(nal, last_nal, ts))
        for pkt in packets:
            self._send_interleaved(pkt)
        self.ts = (self.ts + CLOCK // self.fps) & 0xFFFFFFFF
        self.frame_index += 1

    def _send_interleaved(self, packet):
        framed = b"$" + bytes([self.channel]) + struct.pack("!H", len(packet)) + packet
        self.sock.sendall(framed)

    def send_rtcp_sr(self):
        now = time.time()
        ntp_sec = int(now) + 2_208_988_800
        ntp_frac = int((now - int(now)) * (1 << 32))
        rtcp = struct.pack(
            "!BBHIIIIII",
            0x80, 200, 6, self.ssrc,
            ntp_sec & 0xFFFFFFFF, ntp_frac & 0xFFFFFFFF,
            self.ts & 0xFFFFFFFF, self.packet_count & 0xFFFFFFFF,
            self.octet_count & 0xFFFFFFFF,
        )
        framed = b"$" + bytes([self.channel + 1]) + struct.pack("!H", len(rtcp)) + rtcp
        self.sock.sendall(framed)


class RtspSession:
    def __init__(self, conn, addr, aus, vps, sps, pps, fps, log_path):
        self.conn = conn
        self.addr = addr
        self.aus = aus
        self.vps = vps
        self.sps = sps
        self.pps = pps
        self.fps = fps
        self.log_path = log_path
        self.buffer = b""
        self.session_id = f"{random.randint(0, 0xFFFFFFFF):08X}"
        self.playing = False
        self.client_closed = False
        self.sender = RtpSender(conn, 0, fps)
        self.next_frame = 0.0
        self.next_rtcp = 0.0
        self.base_url = "rtsp://127.0.0.1/track1"

    def log(self, message):
        log(self.log_path, f"[session {self.session_id}] {message}")

    def sdp(self):
        def b64(v):
            return base64.b64encode(v or b"").decode()
        return (
            "v=0\r\n"
            "o=- 0 0 IN IP4 127.0.0.1\r\n"
            "s=CamDeck synthetic HEVC test stream\r\n"
            "c=IN IP4 0.0.0.0\r\n"
            "t=0 0\r\n"
            "a=control:*\r\n"
            "m=video 0 RTP/AVP 96\r\n"
            "a=rtpmap:96 H265/90000\r\n"
            f"a=fmtp:96 sprop-vps={b64(self.vps)};sprop-sps={b64(self.sps)};"
            f"sprop-pps={b64(self.pps)}\r\n"
            "a=control:track1\r\n"
        ).encode()

    def respond(self, request, headers, body=b"", status="200 OK"):
        cseq = request["headers"].get("cseq", "0")
        lines = [f"RTSP/1.0 {status}", f"CSeq: {cseq}"]
        lines.extend(headers)
        if body:
            lines.append(f"Content-Length: {len(body)}")
        head = ("\r\n".join(lines) + "\r\n\r\n").encode()
        self.conn.sendall(head + body)
        self.log(f"response {status} to {request.get('method')}")

    def parse_request(self):
        end = self.buffer.find(b"\r\n\r\n")
        if end < 0:
            return None
        head = self.buffer[:end].decode("utf-8", "replace")
        rest = self.buffer[end + 4:]
        lines = head.split("\r\n")
        parts = lines[0].split(" ")
        if len(parts) < 3:
            self.buffer = rest
            return None
        headers = {}
        for line in lines[1:]:
            if ":" in line:
                k, v = line.split(":", 1)
                headers[k.strip().lower()] = v.strip()
        body_len = int(headers.get("content-length", "0") or 0)
        if len(rest) < body_len:
            return None
        self.buffer = rest[body_len:]
        return {"method": parts[0].upper(), "uri": parts[1], "headers": headers}

    def handle(self, request):
        method = request["method"]
        headers = request["headers"]
        uri = request["uri"]
        if uri.startswith("rtsp://"):
            self.base_url = uri
        if method == "OPTIONS":
            self.respond(request, ["Public: OPTIONS, DESCRIBE, SETUP, PLAY, PAUSE, TEARDOWN, GET_PARAMETER"])
        elif method == "DESCRIBE":
            self.respond(request, ["Content-Type: application/sdp", "Content-Base: " + self.base_url.rstrip("/") + "/"], self.sdp())
        elif method == "SETUP":
            transport = headers.get("transport", "")
            self.log(f"SETUP transport={transport}")
            if "tcp" not in transport.lower():
                self.respond(request, ["Transport: " + transport], status="461 Unsupported Transport")
                return
            match = re.search(r"interleaved=(\d+)(?:-(\d+))?", transport)
            if match:
                self.sender.channel = int(match.group(1))
            self.respond(request, [
                f"Transport: RTP/AVP/TCP;unicast;interleaved={self.sender.channel}-{self.sender.channel + 1};ssrc={self.sender.ssrc:08X}",
                f"Session: {self.session_id};timeout=60",
            ])
        elif method == "PLAY":
            self.playing = True
            self.next_frame = time.monotonic()
            self.next_rtcp = self.next_frame + 1.0
            self.respond(request, [
                "Session: " + self.session_id,
                f"RTP-Info: url={self.base_url.rstrip('/')}/track1;seq={self.sender.seq};rtptime={self.sender.ts}",
                "Range: npt=0.000-",
            ])
            self.log("PLAY accepted; RTP streaming starts at AU 0")
        elif method == "PAUSE":
            self.playing = False
            self.respond(request, ["Session: " + self.session_id])
        elif method == "TEARDOWN":
            self.respond(request, ["Session: " + self.session_id])
            self.client_closed = True
        elif method == "GET_PARAMETER":
            self.respond(request, ["Session: " + self.session_id])
        else:
            self.respond(request, ["Session: " + self.session_id], status="501 Not Implemented")

    def run(self):
        self.conn.settimeout(5.0)
        self.log("client accepted")
        while not self.client_closed:
            try:
                readable, _, _ = select.select([self.conn], [], [], 0.05)
            except (ValueError, OSError):
                break
            if readable:
                try:
                    data = self.conn.recv(65536)
                except socket.timeout:
                    data = b""
                except ConnectionError:
                    break
                if not data:
                    self.log("client disconnected")
                    break
                self.buffer += data
                while True:
                    req = self.parse_request()
                    if req is None:
                        break
                    self.handle(req)
            now = time.monotonic()
            if self.playing and now >= self.next_rtcp:
                try:
                    self.sender.send_rtcp_sr()
                except (ConnectionError, OSError) as exc:
                    self.log(f"rtcp send failed: {exc.__class__.__name__}")
                    break
                self.next_rtcp = now + 1.0
            if self.playing and now >= self.next_frame:
                try:
                    self.sender.send_au(self.aus[self.sender.frame_index % len(self.aus)])
                except (TimeoutError, ConnectionError, OSError) as exc:
                    self.log(f"send failed: {exc.__class__.__name__}")
                    break
                if self.sender.frame_index % (self.fps * 5) == 0:
                    self.log(f"frames_sent={self.sender.frame_index}")
                self.next_frame += 1.0 / self.fps
                if self.next_frame < now - 1.0:
                    self.next_frame = now + 1.0 / self.fps
        try:
            self.conn.close()
        except OSError:
            pass
        self.log("session closed")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, required=True)
    ap.add_argument("--file", required=True)
    ap.add_argument("--fps", type=int, default=6)
    ap.add_argument("--log", default="")
    args = ap.parse_args()

    with open(args.file, "rb") as fh:
        nals = split_annexb(fh.read())
    aus = build_access_units(nals)
    vps, sps, pps = parameter_sets(aus)
    if not aus or not vps or not sps or not pps:
        log(args.log, "invalid HEVC input")
        sys.exit(2)
    log(args.log, f"loaded {len(aus)} access units; vps={len(vps)} sps={len(sps)} pps={len(pps)}")

    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("127.0.0.1", args.port))
    srv.listen(4)
    log(args.log, f"listening on 127.0.0.1:{args.port}")

    while True:
        try:
            conn, addr = srv.accept()
        except KeyboardInterrupt:
            break
        conn.setblocking(True)
        RtspSession(conn, addr, aus, vps, sps, pps, args.fps, args.log).run()


if __name__ == "__main__":
    main()
