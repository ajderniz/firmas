// Entry point. Initializes all processes for Firmas.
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
	chiware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v3"

	cfg "github.com/ajderniz/firmas/internal/config"
	"github.com/ajderniz/firmas/internal/handlers"
	mware "github.com/ajderniz/firmas/internal/middleware"
	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
)

/*
Loads the config values, overwriting them in the following order:

1. Config defaults (built within the binary).
2. Values found in the TOML config file, if any.
3. Values passed via command-line flags, if any.

So, the priority by which the config values are heeded, is inverse to the order
in which they are loaded. A value set in the config file will overwrite the
default, but a flag will win over all.
*/
func parseFlagsAndSetupConfig() error {
  // The only flag value used directly is `cfgFlag`...;
  cfgPath := flag.String("config", "", "Path of the config file")

  // ...; the rest are used to populate the Config struct. The default values
  // are ignored, used only to reflect the defaults set in the Config
  // package.
  flag.Int(   cfg.K_PORT,    cfg.Def(cfg.K_PORT).(int),       "Port number to "+
                                                              "listen on")
  flag.String(cfg.K_ROUTE,   cfg.Def(cfg.K_ROUTE).(string),   "Server route "+
                                                              "to associate "+
                                                              "with the server")

  flag.Bool(  cfg.K_QUIET,   cfg.Def(cfg.K_QUIET).(bool),     "Don't write "+
                                                              "output to "+
                                                              "stdout/stderr")
  flag.String(cfg.K_LOGDIR,  cfg.Def(cfg.K_LOGDIR).(string),  "Directory to "+
                                                              "store log "+
                                                              "files in")
  flag.Bool(  cfg.K_NOLOGF,   cfg.Def(cfg.K_NOLOGF).(bool),   "Don't write "+
                                                              "output to a "+
                                                              "log file")

  flag.String(cfg.K_DBPATH,  cfg.Def(cfg.K_DBPATH).(string),  "Path to "+
                                                              "database")

  flag.String(cfg.K_SECRETF, cfg.Def(cfg.K_SECRETF).(string), "Path of file "+
                                                              "to contain "+
                                                              "token secret")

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

  // `binDir` serves to locate files pointed to by default paths or those set
  // within a config file, which are expected to be either absolute or relative
  // to the binary.
  binPath, err := os.Executable()
  if err != nil { return err }
  binDir := fpath.Dir(binPath)

  // Here we load defaults and/or overwrite them with any values set in a config
  // file...;
  if *cfgPath == "" { err = cfg.Load(fpath.Join(binDir, cfg.FNAME_DEF))
  } else            { cfg.Load(*cfgPath) }
  if err != nil { return err }

  // ...; then, we loop through the relevant keys returned by [cfg.GetPathKeys].
  // We're interested only in those flags that were not explicitly set; hence
  // why we delete them from the `pathKeys` slice during [flag.Visit].
  pathKeys := cfg.GetPathKeys()
  flag.Visit(func (f *flag.Flag) {
    cfg.Set(f.Name, f.Value.(flag.Getter).Get())
    if slices.Contains(pathKeys, f.Name) {
      index := slices.Index(pathKeys, f.Name)
      pathKeys = slices.Delete(pathKeys, index, index+1)
    }
  })
  // As hinted at before, path strings NOT set by a flag are absolute or
  // relative to the binary directory; so, we transform any relative path to an
  // absolute one, or leave it untouched if it already is. If empty, set to
  // default.
  for _, key := range pathKeys {
    path := cfg.Get(key).(string)
    if fpath.IsAbs(path) { continue }
    if path == "" { path = cfg.Def(key).(string) }
    cfg.Set(key, fpath.Join(binDir, path))
  }

  return nil
}

func main() {
  err := parseFlagsAndSetupConfig()
  if err != nil { log.Fatal(err.Error()) }

  // LOG SETUP =================================================================

  logHandlers := []slog.Handler{}

  // If the option [cfg.K_NOLOGF] is `true`, this step is skipped entirely.
  if !cfg.Get(cfg.K_NOLOGF).(bool) {
    logDir := cfg.Get(cfg.K_LOGDIR).(string)

    err = os.MkdirAll(logDir, os.ModePerm)
    if err != nil { log.Fatal(err.Error()) }

    logFile, err := os.OpenFile(
      fpath.Join(logDir, time.Now().Format("060102150405")+".log"),
      os.O_CREATE|os.O_TRUNC|os.O_WRONLY,
      0644,
    )
    if err != nil { log.Fatal(err.Error()) }

    logHandlers = append(logHandlers, slog.NewTextHandler(logFile, nil))
  }

  // If the option [cfg.K_QUIET] is true, this step is also skipped.
  if !cfg.Get(cfg.K_QUIET).(bool) {
    logHandlers = append(logHandlers, slog.NewTextHandler(os.Stdout, nil))
  }

  logger := slog.New(slog.NewMultiHandler(logHandlers...))
  slog.SetDefault(logger)

  // DATABASE SETUP ============================================================

  err = models.OpenDB()
  if err != nil { log.Fatal(err.Error()) }

  // At this point, we set up a goroutine to purge the database of stale
  // fingerprints at every hour.
  purge := func() {
    err := models.PurgeExpiredFingerprints(time.Now().Unix())
    if err != nil { slog.Error(err.Error()) }
  }
  purge()
  go func() { for range time.Tick(time.Hour) { purge() } }()

  // SERVER SETUP ==============================================================

  r := chi.NewRouter()

  r.Use(
    httplog.RequestLogger(
      logger,
      &httplog.Options{
        Level:         slog.LevelInfo,
        Schema:        httplog.SchemaECS.Concise(true),
        RecoverPanics: true,
      },
    ),
    req.GetReqInfo,
    mware.CheckPath,
    chiware.CleanPath,
    chiware.Throttle(10),
  )

  route := cfg.Get(cfg.K_ROUTE).(string)

  // A bare route GET needs an additional route. The missing `page` parameter is
  // handled by the handler function.
  r.Route(route, func(r chi.Router) {
    r.Get( "/",       handlers.GetEntries)
    r.Get( "/{page}", handlers.GetEntries)
    r.Post("/",       handlers.PostEntry)
  })
  r.MethodNotAllowed(handlers.MethodNotAllowed)

  err = handlers.InitTemplate()
  if err != nil { log.Fatal(err.Error()) }

  port := cfg.Get(cfg.K_PORT).(int)

  slog.Info("Firmas v0.1")
  slog.Info("Listening", slog.Int("port", port))

  err = http.ListenAndServe(":"+strconv.Itoa(port), r)
  if err != nil { log.Fatal(err.Error()) }
}
