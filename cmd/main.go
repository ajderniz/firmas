package main

import (
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"

	"github.com/ajderniz/firmas/internal/handlers"
	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
)

const (
	CFG_PATH_DEF = "config.json"
)

func main() {
	port          := flag.Int(   "port",            8080,      "Port number to "+
																													   "listen on")
	quiet         := flag.Bool(  "quiet",           false,     "Output to log "+
																														 "file only")
	logDir        := flag.String("log-dir",         "log",     "Directory in "+
																													   "which to store "+
																													   "log files")
	pageSize      := flag.Int(   "page-size",       10,        "Page size")
	route         := flag.String("route",           "/firmas", "Server route to "+
																														 "associate with "+
																														 "the guestbook")
	tplPath       := flag.String("tpl-path",        "",        "Path to custom "+
		                                                         "Go template")
	tplDelimLeft  := flag.String("tpl-delim-left",  "",        "Left delim for "+
																														 "Go template")
	tplDelimRight := flag.String("tpl-delim-right", "",        "Left delim for "+
		                                                         "Go template")
	flag.Parse()

	if (*tplDelimLeft == "") != (*tplDelimRight == "") {
		log.Fatal("Both template delimiters must be set if custom")
	}

	exePath, err := os.Executable()
	if err != nil { log.Fatal(err.Error()) }
	exeDir := filepath.Dir(exePath)
	err = os.Chdir(exeDir)
	if err != nil { log.Fatal(err.Error()) }

	err = os.MkdirAll(*logDir, os.ModePerm)
	if err != nil { log.Fatal(err.Error()) }
	logFile, err := os.OpenFile(
		*logDir+"/"+time.Now().Format("060102150405")+".log",
		os.O_CREATE|os.O_TRUNC|os.O_WRONLY,
		0644,
	)
	if err != nil { log.Fatal(err.Error()) }

	logHandlers := []slog.Handler{slog.NewTextHandler(logFile, nil)}
	if !*quiet {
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
		middleware.Throttle(20),
	)

	r.Route(*route, func(r chi.Router) {
		r.Get( "/",       handlers.GetEntries)
		r.Get( "/{page}", handlers.GetEntries)
		r.Post("/",       handlers.PostEntry)
	})

	handlers.InitTemplate(*tplPath, *tplDelimLeft, *tplDelimRight)

	handlers.Route = *route
	handlers.PageSize = *pageSize

	slog.Info("Firmas v0.1")
	slog.Info("Listening", slog.Int("port", *port))

	err = http.ListenAndServe(":"+strconv.Itoa(*port), r)
	if err != nil { log.Fatal(err.Error()) }
}
