package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

type Config struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Unit       byte   `json:"unit"`
	TimeoutSec int    `json:"timeoutSec"`
	PollMs     int    `json:"pollMs"`
	PulseMs    int    `json:"pulseMs"`
	CloseInput int    `json:"closeInput"` // 0=未配置,1..8 = X01..X08
}

var cfg = Config{Host: "192.168.1.10", Port: 6789, Unit: 1, TimeoutSec: 3, PollMs: 1000, PulseMs: 500, CloseInput: 0}
var mu sync.Mutex
var lastCmd string
var lastCmdAt time.Time
var logs []string

func logf(format string, a ...any) {
	mu.Lock()
	defer mu.Unlock()
	logs = append([]string{time.Now().Format("15:04:05 ") + fmt.Sprintf(format, a...)}, logs...)
	if len(logs) > 200 {
		logs = logs[:200]
	}
}

var txid uint16

func modbus(fc byte, addr, qty uint16, writeVal *bool) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), time.Duration(cfg.TimeoutSec)*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Duration(cfg.TimeoutSec) * time.Second))
	txid++
	var pdu []byte
	if fc == 5 {
		v := uint16(0)
		if writeVal != nil && *writeVal {
			v = 0xFF00
		}
		pdu = []byte{fc, byte(addr >> 8), byte(addr), byte(v >> 8), byte(v)}
	} else {
		pdu = []byte{fc, byte(addr >> 8), byte(addr), byte(qty >> 8), byte(qty)}
	}
	frame := make([]byte, 7+len(pdu))
	binary.BigEndian.PutUint16(frame[0:], txid)
	binary.BigEndian.PutUint16(frame[4:], uint16(len(pdu)+1))
	frame[6] = cfg.Unit
	copy(frame[7:], pdu)
	if _, err := conn.Write(frame); err != nil {
		return nil, err
	}
	head := make([]byte, 7)
	if _, err := io.ReadFull(conn, head); err != nil {
		return nil, err
	}
	length := int(binary.BigEndian.Uint16(head[4:])) - 1
	body := make([]byte, length)
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, err
	}
	if len(body) > 0 && body[0]&0x80 != 0 {
		return nil, fmt.Errorf("Modbus异常码 %d", body[1])
	}
	return body, nil
}

type Status struct {
	OK        bool     `json:"ok"`
	Error     string   `json:"error"`
	Coils     byte     `json:"coils"` // FC01 输出
	Reg7      uint16   `json:"reg7"`  // FC03 寄存器7, bit0-7 = X01-X08
	Inputs    [8]bool  `json:"inputs"`
	Outputs   [2]bool  `json:"outputs"`
	DoorState string   `json:"doorState"`
	DoorNote  string   `json:"doorNote"`
	ElapsedMs int64    `json:"elapsedMs"`
	Time      string   `json:"time"`
	LastCmd   string   `json:"lastCmd"`
	Logs      []string `json:"logs"`
	Cfg       Config   `json:"cfg"`
}

func readStatus() Status {
	start := time.Now()
	st := Status{Time: time.Now().Format("15:04:05"), LastCmd: lastCmd, Cfg: cfg}
	coils, err := modbus(1, 0, 8, nil)
	if err != nil {
		st.Error = err.Error()
		st.DoorState = "通信异常"
		st.DoorNote = "无法读取设备状态，请检查网络与设备供电。"
		logf("读取失败: %v", err)
	} else {
		if len(coils) >= 3 {
			st.Coils = coils[2]
		}
		reg, err2 := modbus(3, 7, 1, nil)
		if err2 != nil {
			st.Error = err2.Error()
			st.DoorState = "通信异常"
			st.DoorNote = err2.Error()
		} else {
			st.OK = true
			if len(reg) >= 4 {
				st.Reg7 = binary.BigEndian.Uint16(reg[2:])
			}
			for i := 0; i < 8; i++ {
				st.Inputs[i] = st.Reg7>>uint(i)&1 == 1
			}
			st.Outputs[0] = st.Coils&1 == 1
			st.Outputs[1] = st.Coils>>1&1 == 1
			switch {
			case st.Inputs[0]:
				st.DoorState = "已开门到位"
				st.DoorNote = "X01 上升到位信号有效。"
			case cfg.CloseInput >= 1 && cfg.CloseInput <= 8 && st.Inputs[cfg.CloseInput-1]:
				st.DoorState = "已关门到位"
				st.DoorNote = fmt.Sprintf("X%02d 关门到位信号有效。", cfg.CloseInput)
			case st.Outputs[0]:
				st.DoorState = "上升输出中"
				st.DoorNote = "Y01 有输出，尚未收到开门到位信号。"
			case st.Outputs[1]:
				st.DoorState = "下降输出中"
				st.DoorNote = "Y02 有输出，尚未收到关门到位信号。"
			case !lastCmdAt.IsZero() && time.Since(lastCmdAt) > 30*time.Second:
				st.DoorState = "初始状态"
				st.DoorNote = "30秒未检测到到位状态，已回到初始状态。"
				lastCmd = ""
			case lastCmd == "up":
				st.DoorState = "位置未知"
				st.DoorNote = "最近指令为上升，但无到位信号确认，请现场确认门体位置。"
			case lastCmd == "down":
				st.DoorState = "位置未知"
				st.DoorNote = "最近指令为下降，但无到位信号确认，请现场确认门体位置。"
			default:
				st.DoorState = "位置未知"
				st.DoorNote = "无到位信号，无法确认门体位置。"
			}
		}
	}
	st.ElapsedMs = time.Since(start).Milliseconds()
	mu.Lock()
	st.Logs = append([]string{}, logs...)
	mu.Unlock()
	return st
}

func pulse(coil uint16, name string) error {
	on := true
	if _, err := modbus(5, coil, 0, &on); err != nil {
		return err
	}
	logf("%s 触发脉冲 %dms", name, cfg.PulseMs)
	time.Sleep(time.Duration(cfg.PulseMs) * time.Millisecond)
	off := false
	_, err := modbus(5, coil, 0, &off)
	return err
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
	})
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(readStatus())
	})
	http.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		if json.NewDecoder(r.Body).Decode(&c) == nil && c.Host != "" {
			cfg = c
			logf("配置已保存 %s:%d Unit %d", c.Host, c.Port, c.Unit)
		}
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	http.HandleFunc("/api/cmd", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Cmd string `json:"cmd"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		var err error
		switch req.Cmd {
		case "up":
			lastCmd = "up"; lastCmdAt = time.Now()
			err = pulse(0, "上升 Y01")
		case "down":
			lastCmd = "down"; lastCmdAt = time.Now()
			err = pulse(1, "下降 Y02")
		}
		if err != nil {
			logf("指令失败: %v", err)
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	var ln net.Listener
	var err error
	port := 18081
	for ; port < 18091; port++ {
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			break
		}
	}
	if err != nil {
		fmt.Println("启动失败，端口都被占用:", err)
		fmt.Println("按回车退出")
		fmt.Scanln()
		return
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	fmt.Println("自动门上位机已启动:", url, "关闭此窗口退出")
	go func() {
		time.Sleep(500 * time.Millisecond)
		if runtime.GOOS == "windows" {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		}
	}()
	if err := http.Serve(ln, nil); err != nil {
		fmt.Println("服务退出:", err)
		fmt.Println("按回车退出")
		fmt.Scanln()
	}
}
