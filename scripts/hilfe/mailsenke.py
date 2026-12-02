# Nimmt auf 127.0.0.1 jede Mail an und verwirft sie; schreibt nur Empfänger und Betreff mit. Aufruf: mailsenke.py <Port> <Log>
import socketserver, sys, re
PORT, LOG = int(sys.argv[1]), sys.argv[2]
class Senke(socketserver.StreamRequestHandler):
    def sag(self, t): self.wfile.write((t + '\r\n').encode()); self.wfile.flush()
    def handle(self):
        self.sag('220 senke ESMTP'); an = []
        while True:
            z = self.rfile.readline()
            if not z: return
            b = z.decode('utf-8', 'replace').strip(); k = b.upper()
            if k.startswith('EHLO'): self.wfile.write(b'250-senke\r\n250-8BITMIME\r\n250 SIZE 52428800\r\n'); self.wfile.flush()
            elif k.startswith('RCPT'): an.append(b[8:].strip()); self.sag('250 ok')
            elif k.startswith('DATA'):
                self.sag('354 los'); t = b''
                while True:
                    z = self.rfile.readline()
                    if z in (b'.\r\n', b'.\n', b''): break
                    t += z
                m = re.search(rb'^Subject: (.*)$', t, re.M)
                open(LOG, 'a').write(f"{' '.join(an)} | {m[1].decode('utf-8', 'replace').strip() if m else '-'} | {len(t)} Byte\n"); an = []; self.sag('250 angenommen')
            elif k.startswith('QUIT'): self.sag('221 bis dann'); return
            else: self.sag('250 ok')
class Server(socketserver.ThreadingTCPServer): allow_reuse_address = True; daemon_threads = True
Server(('127.0.0.1', PORT), Senke).serve_forever()
