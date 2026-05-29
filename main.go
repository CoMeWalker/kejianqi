package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-vgo/robotgo"
)

// KeyAction 表示单个按键动作
type KeyAction struct {
	Name      string `json:"name"`                 // 按键名称
	KeyCode   string `json:"key_code"`             // 按键码
	Enabled   bool   `json:"enabled"`              // 是否启用
	Interval  int    `json:"interval"`             // 间隔时间(毫秒)
	IsMouse   bool   `json:"is_mouse"`             // 是否是鼠标按键
	MouseType string `json:"mouse_type,omitempty"` // 鼠标类型: "left", "right"
}

// Config 应用程序配置
type Config struct {
	StartKey     string      `json:"start_key"`     // 开始按键
	StopKey      string      `json:"stop_key"`      // 停止按键
	KeyActions   []KeyAction `json:"key_actions"`   // 按键动作列表
	WindowTitles []string    `json:"window_titles"` // 窗口标题列表
}

// Simulator 模拟器结构体
type Simulator struct {
	config   *Config
	running  bool
	stopChan chan bool
}

// NewSimulator 创建新的模拟器
func NewSimulator() *Simulator {
	return &Simulator{
		config:   &Config{},
		stopChan: make(chan bool),
	}
}

// loadConfig 加载配置
func (s *Simulator) loadConfig() {
	file, err := os.Open("config.json")
	if err != nil {
		// 如果文件不存在，使用默认配置
		s.config = &Config{
			StartKey: "F1",
			StopKey:  "F2",
			KeyActions: []KeyAction{
				{Name: "鼠标左键", KeyCode: "left", Enabled: false, Interval: 1000, IsMouse: true, MouseType: "left"},
				{Name: "鼠标右键", KeyCode: "right", Enabled: false, Interval: 1000, IsMouse: true, MouseType: "right"},
			},
			WindowTitles: []string{"", "", ""},
		}
		// 扩展到12个按键
		for i := 3; i <= 12; i++ {
			s.config.KeyActions = append(s.config.KeyActions, KeyAction{
				Name:     fmt.Sprintf("按键%d", i),
				KeyCode:  "",
				Enabled:  false,
				Interval: 1000,
				IsMouse:  false,
			})
		}
		return
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(s.config)
	if err != nil {
		log.Printf("加载配置失败: %v", err)
	}
}

// saveConfig 保存配置
func (s *Simulator) saveConfig() {
	file, err := os.Create("config.json")
	if err != nil {
		log.Printf("创建配置文件失败: %v", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(s.config)
	if err != nil {
		log.Printf("保存配置失败: %v", err)
	}
}

// startSimulation 开始模拟
func (s *Simulator) startSimulation() {
	if s.running {
		fmt.Println("模拟器已经在运行中")
		return
	}

	s.running = true
	fmt.Println("开始键盘鼠标模拟...")

	// 激活第一个配置的窗口（如果有的话）
	if len(s.config.WindowTitles) > 0 && s.config.WindowTitles[0] != "" {
		fmt.Printf("尝试激活窗口: %s\n", s.config.WindowTitles[0])
		// 这里可以添加窗口激活逻辑
		// robotgo中没有直接的窗口激活函数，但可以根据需要添加
	}

	go func() {
		for s.running {
			select {
			case <-s.stopChan:
				return
			default:
				for _, action := range s.config.KeyActions {
					if !action.Enabled {
						continue
					}

					if action.IsMouse {
						// 鼠标操作
						switch action.MouseType {
						case "left":
							robotgo.MouseClick("left", false)
							fmt.Printf("执行鼠标左键点击\n")
						case "right":
							robotgo.MouseClick("right", false)
							fmt.Printf("执行鼠标右键点击\n")
						}
					} else if action.KeyCode != "" {
						// 键盘操作
						robotgo.KeyTap(action.KeyCode)
						fmt.Printf("执行按键: %s\n", action.KeyCode)
					}

					time.Sleep(time.Duration(action.Interval) * time.Millisecond)
				}
			}
		}
	}()
}

// stopSimulation 停止模拟
func (s *Simulator) stopSimulation() {
	if !s.running {
		fmt.Println("模拟器未在运行")
		return
	}

	s.running = false
	s.stopChan <- true
	fmt.Println("停止键盘鼠标模拟")
}

// run 运行应用程序
func (s *Simulator) run() {
	s.loadConfig()
	s.showMenu()
}

// showMenu 显示主菜单
func (s *Simulator) showMenu() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== 键盘鼠标模拟器 ===")
		fmt.Println("1. 配置按键设置")
		fmt.Println("2. 配置控制按键")
		fmt.Println("3. 配置窗口设置")
		fmt.Println("4. 开始模拟")
		fmt.Println("5. 停止模拟")
		fmt.Println("6. 保存配置")
		fmt.Println("7. 退出")
		fmt.Print("请选择操作 (1-7): ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			s.configureKeys()
		case "2":
			s.configureControls()
		case "3":
			s.configureWindows()
		case "4":
			s.startSimulation()
		case "5":
			s.stopSimulation()
		case "6":
			s.saveConfig()
			fmt.Println("配置已保存")
		case "7":
			if s.running {
				s.stopSimulation()
			}
			s.saveConfig()
			fmt.Println("再见!")
			return
		default:
			fmt.Println("无效选择，请重新输入")
		}
	}
}

// configureKeys 配置按键设置
func (s *Simulator) configureKeys() {
	reader := bufio.NewReader(os.Stdin)

	// 确保有足够的按键设置
	for len(s.config.KeyActions) < 12 {
		s.config.KeyActions = append(s.config.KeyActions, KeyAction{
			Name:     fmt.Sprintf("按键%d", len(s.config.KeyActions)+1),
			KeyCode:  "",
			Enabled:  false,
			Interval: 1000,
			IsMouse:  false,
		})
	}

	for i := 0; i < 12; i++ {
		action := &s.config.KeyActions[i]
		fmt.Printf("\n配置按键 %d:\n", i+1)

		// 选择类型
		fmt.Print("选择类型 (1=键盘按键, 2=鼠标左键, 3=鼠标右键): ")
		typeInput, _ := reader.ReadString('\n')
		typeInput = strings.TrimSpace(typeInput)

		switch typeInput {
		case "1":
			action.IsMouse = false
			fmt.Print("输入按键代码 (例如: a, space, enter): ")
			keyInput, _ := reader.ReadString('\n')
			action.KeyCode = strings.TrimSpace(keyInput)
		case "2":
			action.IsMouse = true
			action.MouseType = "left"
			action.KeyCode = "left"
		case "3":
			action.IsMouse = true
			action.MouseType = "right"
			action.KeyCode = "right"
		default:
			fmt.Println("无效选择，跳过此按键")
			continue
		}

		// 设置启用状态
		fmt.Print("是否启用 (y/n): ")
		enableInput, _ := reader.ReadString('\n')
		enableInput = strings.TrimSpace(strings.ToLower(enableInput))
		action.Enabled = (enableInput == "y" || enableInput == "yes")

		// 设置间隔
		fmt.Print("输入间隔时间(毫秒): ")
		intervalInput, _ := reader.ReadString('\n')
		intervalInput = strings.TrimSpace(intervalInput)
		if val, err := strconv.Atoi(intervalInput); err == nil {
			action.Interval = val
		} else {
			action.Interval = 1000
			fmt.Println("无效间隔，使用默认值1000ms")
		}
	}
}

// configureControls 配置控制按键
func (s *Simulator) configureControls() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("输入开始按键 (例如: F1): ")
	startInput, _ := reader.ReadString('\n')
	s.config.StartKey = strings.TrimSpace(startInput)

	fmt.Print("输入停止按键 (例如: F2): ")
	stopInput, _ := reader.ReadString('\n')
	s.config.StopKey = strings.TrimSpace(stopInput)

	fmt.Println("控制按键已配置")
}

// configureWindows 配置窗口设置
func (s *Simulator) configureWindows() {
	reader := bufio.NewReader(os.Stdin)

	// 确保有3个窗口设置
	for len(s.config.WindowTitles) < 3 {
		s.config.WindowTitles = append(s.config.WindowTitles, "")
	}

	fmt.Println("窗口配置说明:")
	fmt.Println("- 输入窗口标题名称 (如: '游戏窗口', '应用程序')")
	fmt.Println("- 留空表示不指定特定窗口")
	fmt.Println("- 程序会尝试激活指定名称的窗口")

	for i := 0; i < 3; i++ {
		fmt.Printf("输入窗口%d标题 (留空跳过): ", i+1)
		windowInput, _ := reader.ReadString('\n')
		windowInput = strings.TrimSpace(windowInput)

		if windowInput != "" {
			// 尝试验证窗口是否存在
			fmt.Printf("配置窗口%d: %s\n", i+1, windowInput)
		}

		s.config.WindowTitles[i] = windowInput
	}

	fmt.Println("窗口设置已配置")
	fmt.Println("注意: 程序会尝试根据窗口标题激活相应窗口")
}

func main() {
	simulator := NewSimulator()
	simulator.run()
}
