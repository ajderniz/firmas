package main

import (
	"flag"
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
	cfgPath := flag.String("config", cfg.FNAME_DEF, "Path of the config file")

	flag.Int(   cfg.K_PORT,    cfg.Def(cfg.K_PORT).(int),       "Port number to "+
																															"listen on")
	flag.String(cfg.K_ROUTE,   cfg.Def(cfg.K_ROUTE).(string),   "Server route "+
																															"to associate "+
																															"with the server")

	flag.Bool(  cfg.K_QUIET,   cfg.Def(cfg.K_QUIET).(bool),     "Output to log "+
																															"file only")
	flag.String(cfg.K_LOGDIR,  cfg.Def(cfg.K_LOGDIR).(string),  "Directory to "+
																															"store log "+
																															"files in")

	flag.String(cfg.K_DBPATH,  cfg.Def(cfg.K_DBPATH).(string),  "Path to "+
																															"database")

	flag.String(cfg.K_SECRET,  cfg.Def(cfg.K_SECRET).(string),  "String used to "+
																															"generate "+
																															"timestamp "+
																															"tokens")
	flag.String(cfg.K_SECRETF, cfg.Def(cfg.K_SECRETF).(string), "Path of file "+
																															"to contain "+
																															"token secret "+
																															"(see: -secret)")

	flag.String(cfg.K_TPLPATH, cfg.Def(cfg.K_TPLPATH).(string), "Path to custom "+
																															"Go template")
	flag.String(cfg.K_DELIML,  cfg.Def(cfg.K_DELIML).(string),  "Left delim for "+
																															"Go template")
	flag.String(cfg.K_DELIMR,  cfg.Def(cfg.K_DELIMR).(string),  "Left delim for "+
																															"Go template")
	flag.Int(   cfg.K_PAGEN,   cfg.Def(cfg.K_PAGEN).(int),      "Number of "+
																															"entries to "+
																															"show per page")

	flag.Parse()

	binDir := ""
	if binPath, err := os.Executable(); err != nil {
		return err
	} else {
		binDir = fpath.Dir(binPath)
	}

	err := cfg.Load(*cfgPath)
	if err != nil { return err }

	pathKeys := cfg.GetPathKeys()
	flag.Visit(func (f *flag.Flag) {
		cfg.Set(f.Name, f.Value.(flag.Getter).Get())
		if slices.Contains(pathKeys, f.Name) {
			index := slices.Index(pathKeys, f.Name)
			pathKeys = slices.Delete(pathKeys, index, index+1)
		}
	})
	for _, key := range pathKeys {
		cfg.Set(key, fpath.Join(binDir, cfg.Get(key).(string)))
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
