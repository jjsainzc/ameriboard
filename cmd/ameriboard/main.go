package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"ameriboard/internal/config"
	"ameriboard/internal/controllers"
	"ameriboard/internal/dvswitchlive"
	"ameriboard/internal/echobridge"
	"ameriboard/internal/listenlive"
	"ameriboard/internal/profiles"
	"ameriboard/internal/reflectorlive"
	"ameriboard/internal/routes"
	"ameriboard/internal/web"
	"ameriboard/internal/ysfreflector"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	gommonlog "github.com/labstack/gommon/log"
)

var validBasePath = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)

var version = "desarrollo"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configPath := flag.String("config", "", "ruta de configuración YAML")
	initPath := flag.String("init-config", "", "crear configuración YAML inicial")
	legacyEnv := flag.String("legacy-env", "", "archivo de entorno anterior")
	proxySocket := flag.String("proxy-socket", "", "socket Unix para el proxy")
	checkProxy := flag.Bool("check-proxy", false, "validar la configuración para el proxy instalado")
	stateDir := flag.String("state-dir", "/var/lib/ameriboard", "directorio privado de perfiles y credenciales")
	generateCredential := flag.String("generate-credential", "", "generar credencial admin o site")
	flag.Parse()
	store := profiles.NewStore(*stateDir)
	if *generateCredential != "" {
		secret, err := store.GenerateCredential(*generateCredential)
		if err != nil {
			return fmt.Errorf("generar credencial: %w", err)
		}
		fmt.Println(secret)
		return nil
	}
	if *initPath != "" {
		cfg, err := config.Initial(*initPath, *legacyEnv)
		if err != nil {
			return err
		}
		log.Printf("Configuración creada con dirección %s", cfg.ListenAddr)
		return nil
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	basePath, err := normalizeBasePath(cfg.BasePath)
	if err != nil {
		return err
	}
	if *checkProxy {
		if basePath != "/ameriboard" {
			return fmt.Errorf("el proxy automático requiere base_path /ameriboard, no %q", basePath)
		}
		return nil
	}
	mainSettings, err := store.LoadMainSettings(profiles.MainSettings{
		Title: cfg.Title, Subtitle: cfg.Subtitle, DVSwitchTitle: profiles.DefaultDVSwitchTitle, NXDNTitle: profiles.DefaultNXDNTitle, EchoLinkTitle: profiles.DefaultEchoLinkTitle,
	})
	if err != nil {
		return fmt.Errorf("cargar configuración principal guardada: %w", err)
	}
	cfg.Title = mainSettings.Title
	cfg.Subtitle = mainSettings.Subtitle
	frontend, err := web.Handler(basePath)
	if err != nil {
		return err
	}

	reflector := controllers.NewReflectorService(controllers.ReflectorConfig{
		Title: cfg.Title, Subtitle: cfg.Subtitle, Badge: cfg.Badge, DVSwitchTitle: mainSettings.DVSwitchTitle, NXDNTitle: mainSettings.NXDNTitle, EchoLinkTitle: mainSettings.EchoLinkTitle,
		YSFReflector: cfg.YSFReflector, TGIFTalkgroup: cfg.TGIFTalkgroup,
		YSFReflectorConfig:   cfg.YSFReflectorConfig,
		PYSFReflectorConfig:  cfg.PYSFReflectorConfig,
		PYSFReflectorService: cfg.PYSFReflectorService,
		BridgeCall:           cfg.BridgeCall, YSFLogDir: cfg.YSFLogDir, DMRLogDir: cfg.DMRLogDir,
		EchoLinkCommand:       cfg.EchoLinkCommand,
		EchoLinkHistoryFile:   filepath.Join(*stateDir, "echolink-history.json"),
		EchoLinkNodesFile:     filepath.Join(*stateDir, "echolink_nodes.json"),
		EchoLinkPermanentFile: filepath.Join(*stateDir, "echolink-permanent.json"),
		RadioIDNamesFile:      filepath.Join(*stateDir, "radioid_names.json"),
		BridgeConfigDir:       "/opt",
		Monitoring:            mainSettings.Monitoring,
	})
	nodesCtx, stopNodes := context.WithCancel(context.Background())
	nodesDone, nodesErr := reflector.StartEchoLinkNodeRefresh(nodesCtx)
	if nodesErr != nil {
		log.Printf("No se pudo cargar el catálogo de nodos EchoLink: %v", nodesErr)
	}
	defer func() {
		stopNodes()
		if nodesDone != nil {
			<-nodesDone
		}
	}()
	if err := reflector.RestoreEchoLinkConnections(); err != nil {
		return fmt.Errorf("restaurar conexiones permanentes de EchoLink: %w", err)
	}
	sites := profiles.NewHandler(store)
	// Un fallo del reflector propio no impide arrancar el panel.
	ownReflectors, err := ysfreflector.NewManager(*stateDir)
	if err != nil {
		log.Printf("Reflector YSF propio no disponible: %v", err)
	} else {
		ownReflectors.Start()
		defer ownReflectors.Close()
		sites.SetYSFReflectors(ownReflectors)
		reflector.SetOwnReflectors(ownReflectors.Statuses)
		if cfg.ListenLiveEnabled {
			sites.SetYSFReflectorsLive(reflectorlive.NewRelays(ownReflectors.Subscribe))
		}
	}
	var echoSource echobridge.Source
	if cfg.ListenLiveEnabled {
		nxdnLive := reflectorlive.New("/etc/NXDNReflector.ini")
		sites.SetNXDNLive(nxdnLive)
		defer nxdnLive.Close()
		ysfLive := reflectorlive.NewYSF(cfg.YSFReflectorConfig)
		sites.SetYSFLive(ysfLive)
		defer ysfLive.Close()
		pysfLive := reflectorlive.NewPYSF(cfg.PYSFReflectorConfig, cfg.PYSFReflectorService)
		sites.SetPYSFLive(pysfLive)
		defer pysfLive.Close()
		dvLive := dvswitchlive.New("/opt/Analog_Bridge/Analog_Bridge.ini")
		sites.SetDVSwitchLive(dvLive)
		defer dvLive.Close()
		live, err := listenlive.New(cfg.ListenLivePort, cfg.EchoLinkCommand)
		if err != nil {
			log.Printf("Listen Live no disponible: %v", err)
		} else {
			sites.SetListenLive(live)
			reflector.SetListenLiveStation(live.Station)
			defer live.Close()
			echoSource = live
		}
	}
	if ownReflectors != nil {
		bridge := echobridge.New(*stateDir, echobridge.DefaultPaths(), echoSource, ownReflectors.Port)
		bridge.Start()
		// Se cierra antes que Listen Live y que los reflectores (orden inverso de defer).
		defer bridge.Close()
		sites.SetEchoLinkBridge(bridge)
	}
	sites.SetEchoLinkActionExecutor(func(ctx context.Context, action profiles.EchoLinkAction) (string, error) {
		return reflector.ExecuteEchoLinkAction(ctx, controllers.EchoLinkActionRequest{
			Action: action.Action, Callsign: action.Callsign, IP: action.IP, Message: action.Message,
			Command: action.Command, Query: action.Query, Permanent: action.Permanent,
		})
	})
	sites.SetMainSettings(mainSettings, func(settings profiles.MainSettings) {
		reflector.SetDashboardSettings(settings.Title, settings.Subtitle, settings.DVSwitchTitle, settings.NXDNTitle, settings.EchoLinkTitle, settings.Monitoring)
	})
	defer reflector.Close()
	e := newServer(basePath, frontend, reflector, sites)
	tcp, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("escuchar en %s: %w", cfg.ListenAddr, err)
	}
	defer tcp.Close()

	server := &http.Server{Handler: e}
	errors := make(chan error, 2)
	if *proxySocket != "" {
		socket, err := net.Listen("unix", *proxySocket)
		if err != nil {
			return fmt.Errorf("abrir socket del proxy: %w", err)
		}
		defer socket.Close()
		if err := os.Chmod(*proxySocket, 0666); err != nil {
			return fmt.Errorf("configurar socket del proxy: %w", err)
		}
		go func() { errors <- server.Serve(socket) }()
	}
	log.Printf("Escuchando en %s bajo subruta %s", cfg.ListenAddr, basePath)
	go func() { errors <- server.Serve(tcp) }()
	if err := notifyReady(); err != nil {
		server.Close()
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err = <-errors:
		server.Close()
		if err != http.ErrServerClosed {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			server.Close()
			return fmt.Errorf("detener servidor: %w", err)
		}
	}
	return nil
}

func notifyReady() error {
	address := os.Getenv("NOTIFY_SOCKET")
	if address == "" {
		return nil
	}
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: address, Net: "unixgram"})
	if err != nil {
		return fmt.Errorf("conectar a systemd: %w", err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("READY=1")); err != nil {
		return fmt.Errorf("notificar a systemd: %w", err)
	}
	return nil
}

func newServer(basePath string, frontend http.Handler, reflector *controllers.ReflectorService, sites *profiles.Handler) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Logger.SetLevel(gommonlog.INFO)
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	routes.Register(e, basePath, frontend, reflector, sites)
	e.GET(basePath+"/api/version", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.JSON(http.StatusOK, map[string]string{"version": version})
	})
	return e
}

func normalizeBasePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return "", nil
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = strings.TrimRight(p, "/")
	if !validBasePath.MatchString(p) {
		return "", fmt.Errorf("BASE_PATH inválido: %q", p)
	}
	for _, segment := range strings.Split(p, "/") {
		if segment == "." || segment == ".." {
			return "", fmt.Errorf("BASE_PATH inválido: %q", p)
		}
	}
	return p, nil
}
