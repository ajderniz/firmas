package main

import (
	"flag"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	fpath "path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"

	cfg "github.com/ajderniz/firmas/internal/config"
	"github.com/ajderniz/firmas/internal/handlers"
	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
)

func parseFlagsAndSetupConfig() error {
	fCfgPath := flag.String("config", "", "Path of the config file")

	flag.Int(   cfg.K_PORT,    8080,  "Port number to listen on")
	flag.String(cfg.K_ROUTE,   "/",   "Server route to associate with the server")

	flag.Bool(  cfg.K_QUIET,   false, "Output to log file only")
	flag.String(cfg.K_LOGDIR,  "",    "Directory to store log files in")

	flag.String(cfg.K_DBPATH,  "",    "Path to database")

	flag.String(cfg.K_SECRET,  "",    "String used to generate timestamp tokens")

	flag.String(cfg.K_TPLPATH, "",    "Path to custom Go template")
	flag.String(cfg.K_DELIML,  "",    "Left delim for Go template")
	flag.String(cfg.K_DELIMR,  "",    "Left delim for Go template")
	flag.Int(   cfg.K_PAGEN,   10,    "Number of entries to show per page")

	flag.Parse()

	binDir := ""
	if binPath, err := os.Executable(); err != nil {
		return err
	} else {
		binDir = fpath.Dir(binPath)
	}

	var cfgPath string
	if *fCfgPath != "" { cfgPath = *fCfgPath
	} else  					 { cfgPath = fpath.Join(binDir, cfg.FNAME_DEF) }
	err := cfg.Load(cfgPath)
	if err != nil { return err }

	pathKeys := cfg.GetPathKeys()
	pathKeySetMap := map[string]bool{}
	for _, pk := range pathKeys {
		pathKeySetMap[pk] = false
	}
	flag.Visit(func (f *flag.Flag) {
		g := f.Value.(flag.Getter)
		cfg.Set(f.Name, g.Get())
		if slices.Contains(pathKeys, f.Name) { pathKeySetMap[f.Name] = true }
	})
	for key, set := range pathKeySetMap {
		if !set {
			path := cfg.Get(key).(string)
			if !fs.ValidPath(path) { return err }
			cfg.Set(key, fpath.Join(binDir, cfg.Get(key).(string))) }
	}

	return nil
}

func main() {
	err := parseFlagsAndSetupConfig()
	if err != nil { log.Fatal(err.Error()) }

	logDir := cfg.Get(cfg.K_LOGDIR).(string)

	err = os.MkdirAll(logDir, os.ModePerm)
	if err != nil { log.Fatal(err.Error()) }

	logFile, err := os.OpenFile(
		fpath.Join(logDir, time.Now().Format("060102150405")+".log"),
		os.O_CREATE|os.O_TRUNC|os.O_WRONLY,
		0644,
	)
	if err != nil { log.Fatal(err.Error()) }

	logHandlers := []slog.Handler{slog.NewTextHandler(logFile, nil)}
	if !cfg.Get(cfg.K_QUIET).(bool) {
		logHandlers = append(logHandlers, slog.NewTextHandler(os.Stdout, nil))
	}
	logger := slog.New(slog.NewMultiHandler(logHandlers...))
	slog.SetDefault(logger)

	err = models.OpenDB()
	if err != nil { log.Fatal(err.Error()) }

	purge := func() {
		err := models.PurgeExpiredFingerprints(time.Now().Unix())
		if err != nil { slog.Error(err.Error()) }
	}
	purge()
	go func() { for range time.Tick(time.Hour) { purge() } }()

	r := chi.NewRouter()

	r.Use(
		httplog.RequestLogger(
			logger,
			&httplog.Options{
				Level:  			 slog.LevelInfo,
				Schema: 			 httplog.SchemaECS.Concise(true),
				RecoverPanics: true,
			},
		),
		req.Middleware,
		middleware.CleanPath,
		middleware.Throttle(10),
	)

	route := cfg.Get(cfg.K_ROUTE).(string)

	r.Route(route, func(r chi.Router) {
		r.Get( "/",       handlers.GetEntries)
		r.Get( "/{page}", handlers.GetEntries)
		r.Post("/",       handlers.PostEntry)
	})

	err = handlers.InitTemplate()
	if err != nil { log.Fatal(err.Error()) }

	port := cfg.Get(cfg.K_PORT).(int)

	slog.Info("Firmas v0.1")
	slog.Info("Listening", slog.Int("port", port))

	err = http.ListenAndServe(":"+strconv.Itoa(port), r)
	if err != nil { log.Fatal(err.Error()) }
}
