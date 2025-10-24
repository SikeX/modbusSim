package gui

import (
    "context"
    "fmt"
    "log"
    "sort"
    "strconv"
    "strings"
    "time"

    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/container"
    "fyne.io/fyne/v2/data/binding"
    "fyne.io/fyne/v2/dialog"
    "fyne.io/fyne/v2/layout"
    "fyne.io/fyne/v2/theme"
    "fyne.io/fyne/v2/widget"
    "github.com/cto-new/modbus-simulator/internal/config"
    "github.com/cto-new/modbus-simulator/internal/generator"
    "github.com/cto-new/modbus-simulator/internal/register"
    "github.com/cto-new/modbus-simulator/internal/server"
)

type App struct {
    app        fyne.App
    window     fyne.Window
    cfg        *config.Config
    servers    []*server.Server
    logBinding binding.String
    logText    *widget.Entry

    statusLabel *widget.Label
    configPath  string

    serverList    *widget.List
    registerList  *widget.List
    monitorList   *widget.List
    selectedServer   int
    selectedRegister int

    serverNameEntry *widget.Entry
    slaveIDEntry    *widget.Entry
    protocolSelect  *widget.Select
    tcpAddressEntry *widget.Entry
    tcpPortEntry    *widget.Entry
    rtuDeviceEntry  *widget.Entry
    rtuBaudEntry    *widget.Entry
    rtuDataBitsEntry *widget.Entry
    rtuStopBitsEntry *widget.Entry
    rtuParitySelect *widget.Select

    tcpContainer fyne.CanvasObject
    rtuContainer fyne.CanvasObject

    monitorCancel context.CancelFunc
}

func NewApp() *App {
    myApp := app.New()
    myApp.Settings().SetTheme(&chineseTheme{})

    window := myApp.NewWindow("Modbus TCP/RTU 从站模拟器")
    window.Resize(fyne.NewSize(1200, 800))

    logBinding := binding.NewString()

    return &App{
        app:        myApp,
        window:     window,
        cfg:        config.DefaultConfig(),
        logBinding: logBinding,
    }
}

func (a *App) Run() {
    a.setupUI()
    a.window.ShowAndRun()
}

func (a *App) setupUI() {
    a.statusLabel = widget.NewLabel("状态: 未连接")

    a.logText = widget.NewMultiLineEntry()
    a.logText.Wrapping = fyne.TextWrapWord
    a.logText.Disable()
    a.logText.Bind(a.logBinding)

    content := container.NewBorder(
        a.createToolbar(),
        a.createStatusBar(),
        nil,
        nil,
        container.NewVSplit(
            a.createMainContent(),
            container.NewVBox(
                widget.NewLabel("日志"),
                container.NewScroll(a.logText),
            ),
        ),
    )

    a.window.SetContent(content)
    a.setupMenu()
}

func (a *App) createToolbar() *fyne.Container {
    startBtn := widget.NewButtonWithIcon("启动服务器", theme.MediaPlayIcon(), func() {
        a.startServer()
    })

    stopBtn := widget.NewButtonWithIcon("停止服务器", theme.MediaStopIcon(), func() {
        a.stopServer()
    })

    toolbar := container.NewHBox(
        startBtn,
        stopBtn,
        layout.NewSpacer(),
    )

    return toolbar
}

func (a *App) createStatusBar() *fyne.Container {
    return container.NewHBox(
        a.statusLabel,
        layout.NewSpacer(),
        widget.NewLabel("v1.0"),
    )
}

func (a *App) createMainContent() *fyne.Container {
    tabs := container.NewAppTabs(
        container.NewTabItem("连接配置", a.createConnectionTab()),
        container.NewTabItem("寄存器配置", a.createRegisterTab()),
        container.NewTabItem("实时监控", a.createMonitorTab()),
    )

    return tabs
}

func (a *App) createConnectionTab() *fyne.Container {
    protocolSelect := widget.NewSelect([]string{"TCP", "RTU"}, func(value string) {
        a.log(fmt.Sprintf("选择协议: %s", value))
    })
    protocolSelect.SetSelected("TCP")

    addressEntry := widget.NewEntry()
    addressEntry.SetPlaceHolder("0.0.0.0")
    addressEntry.SetText("0.0.0.0")

    portEntry := widget.NewEntry()
    portEntry.SetPlaceHolder("502")
    portEntry.SetText("502")

    slaveIDEntry := widget.NewEntry()
    slaveIDEntry.SetPlaceHolder("1")
    slaveIDEntry.SetText("1")

    form := &widget.Form{
        Items: []*widget.FormItem{
            {Text: "协议类型", Widget: protocolSelect},
            {Text: "监听地址", Widget: addressEntry},
            {Text: "端口号", Widget: portEntry},
            {Text: "从站地址", Widget: slaveIDEntry},
        },
    }

    return container.NewVBox(
        widget.NewCard("Modbus 连接设置", "", form),
        layout.NewSpacer(),
    )
}

func (a *App) createRegisterTab() *fyne.Container {
    registerList := widget.NewList(
        func() int { return 0 },
        func() fyne.CanvasObject {
            return widget.NewLabel("寄存器")
        },
        func(id widget.ListItemID, item fyne.CanvasObject) {
        },
    )

    addBtn := widget.NewButton("添加寄存器块", func() {
        a.showAddRegisterDialog()
    })

    return container.NewBorder(
        container.NewVBox(addBtn),
        nil,
        nil,
        nil,
        registerList,
    )
}

func (a *App) createMonitorTab() *fyne.Container {
    monitorLabel := widget.NewLabel("实时监控功能正在开发中...")

    refreshBtn := widget.NewButton("刷新数据", func() {
        a.refreshMonitor()
    })

    return container.NewBorder(
        refreshBtn,
        nil,
        nil,
        nil,
        container.NewScroll(monitorLabel),
    )
}

func (a *App) setupMenu() {
    fileMenu := fyne.NewMenu("文件",
        fyne.NewMenuItem("打开配置...", func() {
            a.showOpenDialog()
        }),
        fyne.NewMenuItem("保存配置...", func() {
            a.showSaveDialog()
        }),
        fyne.NewMenuItemSeparator(),
        fyne.NewMenuItem("退出", func() {
            a.window.Close()
        }),
    )

    helpMenu := fyne.NewMenu("帮助",
        fyne.NewMenuItem("关于", func() {
            a.showAboutDialog()
        }),
        fyne.NewMenuItem("使用说明", func() {
            a.showHelpDialog()
        }),
    )

    mainMenu := fyne.NewMainMenu(fileMenu, helpMenu)
    a.window.SetMainMenu(mainMenu)
}

func (a *App) startServer() {
    if len(a.servers) > 0 {
        dialog.ShowInformation("提示", "服务器已在运行", a.window)
        return
    }

    if len(a.cfg.Servers) == 0 {
        dialog.ShowError(fmt.Errorf("没有配置的服务器"), a.window)
        return
    }

    for _, serverCfg := range a.cfg.Servers {
        srv, err := server.New(serverCfg, a.log)
        if err != nil {
            dialog.ShowError(fmt.Errorf("创建服务器失败: %w", err), a.window)
            return
        }

        if err := srv.Start(); err != nil {
            dialog.ShowError(fmt.Errorf("启动服务器失败: %w", err), a.window)
            return
        }

        a.servers = append(a.servers, srv)
    }

    a.statusLabel.SetText("状态: 运行中")
    a.log("所有服务器已启动")
}

func (a *App) stopServer() {
    for _, srv := range a.servers {
        srv.Stop()
    }
    a.servers = nil
    a.statusLabel.SetText("状态: 已停止")
    a.log("所有服务器已停止")
}

func (a *App) showAddRegisterDialog() {
    dialog.ShowInformation("添加寄存器", "添加寄存器功能正在开发中", a.window)
}

func (a *App) refreshMonitor() {
    a.log("刷新监控数据...")
}

func (a *App) showOpenDialog() {
    dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
        if err != nil || reader == nil {
            return
        }
        defer reader.Close()

        cfg, err := config.Load(reader.URI().Path())
        if err != nil {
            dialog.ShowError(fmt.Errorf("加载配置失败: %w", err), a.window)
            return
        }

        a.cfg = cfg
        a.configPath = reader.URI().Path()
        a.log(fmt.Sprintf("配置已加载: %s", reader.URI().Path()))
        dialog.ShowInformation("成功", "配置文件加载成功", a.window)
    }, a.window)
}

func (a *App) showSaveDialog() {
    dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
        if err != nil || writer == nil {
            return
        }
        defer writer.Close()

        path := writer.URI().Path()
        if err := a.cfg.Save(path); err != nil {
            dialog.ShowError(fmt.Errorf("保存配置失败: %w", err), a.window)
            return
        }

        a.configPath = path
        a.log(fmt.Sprintf("配置已保存: %s", path))
        dialog.ShowInformation("成功", "配置文件保存成功", a.window)
    }, a.window)
}

func (a *App) showAboutDialog() {
    about := dialog.NewInformation(
        "关于",
        "Modbus TCP/RTU 从站模拟器\n版本: 1.0\n\n支持多种数据生成模型和完整的 Modbus 协议栈",
        a.window,
    )
    about.Show()
}

func (a *App) showHelpDialog() {
    help := dialog.NewInformation(
        "使用说明",
        "1. 在\"连接配置\"标签页配置 Modbus 协议参数\n"+
            "2. 在\"寄存器配置\"标签页添加和配置寄存器块\n"+
            "3. 点击\"启动服务器\"开始模拟\n"+
            "4. 使用\"实时监控\"查看当前寄存器值\n"+
            "5. 可以保存/加载配置文件以便重用",
        a.window,
    )
    help.Show()
}

func (a *App) log(message string) {
    timestamp := time.Now().Format("15:04:05")
    logMsg := fmt.Sprintf("[%s] %s\n", timestamp, message)

    current, _ := a.logBinding.Get()
    a.logBinding.Set(current + logMsg)

    log.Print(message)
}

type chineseTheme struct{}

func (t *chineseTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) fyne.Color {
    return theme.DefaultTheme().Color(name, variant)
}

func (t *chineseTheme) Font(style fyne.TextStyle) fyne.Resource {
    return theme.DefaultTheme().Font(style)
}

func (t *chineseTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
    return theme.DefaultTheme().Icon(name)
}

func (t *chineseTheme) Size(name fyne.ThemeSizeName) float32 {
    return theme.DefaultTheme().Size(name)
}

func AllRegisterTypes() []register.RegisterType {
    return []register.RegisterType{
        register.Coil,
        register.DiscreteInput,
        register.InputRegister,
        register.HoldingRegister,
    }
}
