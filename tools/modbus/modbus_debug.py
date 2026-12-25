#!/usr/bin/env python3
"""Modbus TCP 调试工具（零依赖，仅标准库）

用法示例:
  python3 modbus_debug.py 192.168.1.10 read-holding 0 10
  python3 modbus_debug.py 192.168.1.10 read-input 0 10 --unit 1
  python3 modbus_debug.py 192.168.1.10 read-coils 0 16
  python3 modbus_debug.py 192.168.1.10 read-discrete 0 16
  python3 modbus_debug.py 192.168.1.10 write-reg 100 1234
  python3 modbus_debug.py 192.168.1.10 write-regs 100 1 2 3
  python3 modbus_debug.py 192.168.1.10 write-coil 5 1
  python3 modbus_debug.py 192.168.1.10 monitor holding 0 10 --interval 1
  python3 modbus_debug.py --simulator 1502   # 启动本地模拟从站自测
"""
import argparse, socket, struct, sys, threading, time

EXCEPTIONS = {1: "非法功能码", 2: "非法数据地址", 3: "非法数据值", 4: "从站设备故障",
              5: "确认(处理中)", 6: "从站忙", 8: "存储奇偶校验错误", 10: "网关路径不可用", 11: "网关目标无响应"}

class ModbusError(Exception):
    pass

class Client:
    def __init__(self, host, port=502, unit=1, timeout=3.0):
        self.host, self.port, self.unit, self.timeout = host, port, unit, timeout
        self.tid = 0
        self.sock = None

    def connect(self):
        self.sock = socket.create_connection((self.host, self.port), timeout=self.timeout)
        return self

    def close(self):
        if self.sock:
            self.sock.close(); self.sock = None

    def _request(self, pdu: bytes) -> bytes:
        self.tid = (self.tid + 1) & 0xFFFF
        mbap = struct.pack(">HHHB", self.tid, 0, len(pdu) + 1, self.unit)
        frame = mbap + pdu
        print(f"TX: {frame.hex(' ')}")
        self.sock.sendall(frame)
        header = self._recv_exact(7)
        tid, pid, length, unit = struct.unpack(">HHHB", header)
        body = self._recv_exact(length - 1)
        print(f"RX: {(header + body).hex(' ')}")
        if body and body[0] & 0x80:
            code = body[1] if len(body) > 1 else 0
            raise ModbusError(f"异常响应 功能码={body[0] & 0x7F} 异常码={code} ({EXCEPTIONS.get(code, '未知')})")
        return body

    def _recv_exact(self, n):
        data = b""
        while len(data) < n:
            chunk = self.sock.recv(n - len(data))
            if not chunk:
                raise ModbusError("连接被对方关闭")
            data += chunk
        return data

    def read_bits(self, fc, addr, count):
        body = self._request(struct.pack(">BHH", fc, addr, count))
        nbytes = body[1]
        bits = []
        for i in range(count):
            bits.append(bool(body[2 + i // 8] >> (i % 8) & 1))
        return bits

    def read_regs(self, fc, addr, count):
        body = self._request(struct.pack(">BHH", fc, addr, count))
        nbytes = body[1]
        return list(struct.unpack(f">{nbytes // 2}H", body[2:2 + nbytes]))

    def write_coil(self, addr, value):
        self._request(struct.pack(">BHH", 5, addr, 0xFF00 if value else 0x0000))

    def write_reg(self, addr, value):
        self._request(struct.pack(">BHH", 6, addr, value & 0xFFFF))

    def write_regs(self, addr, values):
        payload = struct.pack(f">{len(values)}H", *[v & 0xFFFF for v in values])
        self._request(struct.pack(">BHHB", 16, addr, len(values), len(payload)) + payload)

def fmt_regs(addr, values):
    for i, v in enumerate(values):
        signed = v - 65536 if v > 32767 else v
        f32 = ""
        if i % 2 == 0 and i + 1 < len(values):
            f = struct.unpack(">f", struct.pack(">HH", v, values[i + 1]))[0]
            f32 = f"  float32(AB)={f:.6g}"
        print(f"  [{addr + i}] 0x{v:04X}  uint={v}  int={signed}{f32}")

def fmt_bits(addr, bits):
    for i, b in enumerate(bits):
        print(f"  [{addr + i}] {'ON' if b else 'OFF'}")

READ_FC = {"coils": 1, "discrete": 2, "holding": 3, "input": 4}

def do_read(c, kind, addr, count):
    fc = READ_FC[kind]
    if kind in ("coils", "discrete"):
        fmt_bits(addr, c.read_bits(fc, addr, count))
    else:
        fmt_regs(addr, c.read_regs(fc, addr, count))

# ---------------- 本地模拟从站（自测用） ----------------
class Simulator:
    def __init__(self):
        self.coils = [False] * 1000
        self.discrete = [i % 2 == 0 for i in range(1000)]
        self.holding = [i * 10 for i in range(1000)]
        self.input = [1000 + i for i in range(1000)]

    def handle(self, pdu):
        fc = pdu[0]
        try:
            if fc in (1, 2):
                addr, count = struct.unpack(">HH", pdu[1:5])
                src = self.coils if fc == 1 else self.discrete
                out = bytearray((count + 7) // 8)
                for i in range(count):
                    if src[addr + i]:
                        out[i // 8] |= 1 << (i % 8)
                return bytes([fc, len(out)]) + bytes(out)
            if fc in (3, 4):
                addr, count = struct.unpack(">HH", pdu[1:5])
                src = self.holding if fc == 3 else self.input
                payload = struct.pack(f">{count}H", *src[addr:addr + count])
                return bytes([fc, len(payload)]) + payload
            if fc == 5:
                addr, val = struct.unpack(">HH", pdu[1:5])
                self.coils[addr] = val == 0xFF00
                return pdu[:5]
            if fc == 6:
                addr, val = struct.unpack(">HH", pdu[1:5])
                self.holding[addr] = val
                return pdu[:5]
            if fc == 16:
                addr, count = struct.unpack(">HH", pdu[1:5])
                values = struct.unpack(f">{count}H", pdu[6:6 + count * 2])
                self.holding[addr:addr + count] = values
                return pdu[:5]
            return bytes([fc | 0x80, 1])
        except (IndexError, struct.error):
            return bytes([fc | 0x80, 2])

    def serve(self, port):
        srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        srv.bind(("0.0.0.0", port)); srv.listen(5)
        print(f"模拟从站已启动，监听端口 {port}，Ctrl+C 退出")
        while True:
            conn, peer = srv.accept()
            threading.Thread(target=self._client, args=(conn,), daemon=True).start()

    def _client(self, conn):
        with conn:
            while True:
                header = b""
                while len(header) < 7:
                    chunk = conn.recv(7 - len(header))
                    if not chunk:
                        return
                    header += chunk
                tid, pid, length, unit = struct.unpack(">HHHB", header)
                pdu = b""
                while len(pdu) < length - 1:
                    chunk = conn.recv(length - 1 - len(pdu))
                    if not chunk:
                        return
                    pdu += chunk
                resp = self.handle(pdu)
                conn.sendall(struct.pack(">HHHB", tid, 0, len(resp) + 1, unit) + resp)

def main():
    p = argparse.ArgumentParser(description="Modbus TCP 调试工具")
    p.add_argument("--simulator", type=int, metavar="PORT", help="启动本地模拟从站")
    p.add_argument("host", nargs="?", help="设备 IP")
    p.add_argument("cmd", nargs="?", choices=["read-coils", "read-discrete", "read-holding", "read-input",
                                               "write-coil", "write-reg", "write-regs", "monitor"])
    p.add_argument("args", nargs="*", help="地址/数量/值")
    p.add_argument("--port", type=int, default=502)
    p.add_argument("--unit", type=int, default=1, help="从站地址 Unit ID")
    p.add_argument("--timeout", type=float, default=3.0)
    p.add_argument("--interval", type=float, default=1.0, help="monitor 轮询间隔秒")
    a = p.parse_args()

    if a.simulator:
        Simulator().serve(a.simulator); return
    if not a.host or not a.cmd:
        p.print_help(); sys.exit(1)

    nums = [int(x, 0) for x in a.args if not x.isalpha()]
    c = Client(a.host, a.port, a.unit, a.timeout)
    try:
        c.connect()
        print(f"已连接 {a.host}:{a.port} unit={a.unit}")
        if a.cmd.startswith("read-"):
            do_read(c, a.cmd[5:], nums[0], nums[1] if len(nums) > 1 else 1)
        elif a.cmd == "write-coil":
            c.write_coil(nums[0], nums[1]); print(f"线圈 [{nums[0]}] 已写入 {'ON' if nums[1] else 'OFF'}")
        elif a.cmd == "write-reg":
            c.write_reg(nums[0], nums[1]); print(f"寄存器 [{nums[0]}] 已写入 {nums[1]}")
        elif a.cmd == "write-regs":
            c.write_regs(nums[0], nums[1:]); print(f"寄存器 [{nums[0]}..{nums[0] + len(nums) - 2}] 已写入 {nums[1:]}")
        elif a.cmd == "monitor":
            kind = next((x for x in a.args if x in READ_FC), "holding")
            addr, count = nums[0], nums[1] if len(nums) > 1 else 1
            print(f"轮询 {kind} [{addr}..{addr + count - 1}]，Ctrl+C 停止")
            while True:
                print(time.strftime("%H:%M:%S"))
                do_read(c, kind, addr, count)
                time.sleep(a.interval)
    except (ModbusError, OSError) as e:
        print(f"错误: {e}", file=sys.stderr); sys.exit(1)
    except KeyboardInterrupt:
        print("\n已停止")
    finally:
        c.close()

if __name__ == "__main__":
    main()
