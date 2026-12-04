/*
Package `config` handles config defaults, as well as loading custom values from
a JSON config file.
*/
package config

import (
  "encoding/json/v2"
  "errors"
  "log/slog"
  "math"
  "os"
  fpath "path/filepath"
  refl "reflect"
  "slices"
  "strings"
)

type _Config map[string]any

const (
  _DIR_DEF  = "firmas"
  FNAME_DEF = "firmas.json"

  // Constant strings starting with 'K_' are normalized config tags. Used to
  // minimize typo-derived errors across all applications of the `config`
  // package, as well as to link these values to the custom flags exposed by
  // the `firmas` command.

  K_PORT   = "port"
  K_ROUTE  = "route"

  K_QUIET  = "quiet"
  K_LOGDIR = "log-dir"
  K_NOLOGF  = "no-log"

  K_DBPATH = "db-path"

  K_SECRETF = "secret-file"

  K_TPLPATH = "tpl-path"
  K_DELIML  = "delim-left"
  K_DELIMR  = "delim-right"
  K_PAGEN   = "page-size"
)

var (
  // Alternative paths to look up in [Load] if no path is provided, or if `path`
  // points to a nonexistent file.
  _AltPaths []string

  // Suffixes for config keys that are intended to be interpreted as file paths.
  _PathSuffixes = []string{ "-path", "-dir", "-file" }

  _Default = _Config{
    K_PORT:  8080,
    K_ROUTE: "/",

    K_QUIET:  false,
    K_LOGDIR: "firmas_log",
    K_NOLOGF: false,

    K_DBPATH: "firmas.db",

    K_SECRETF: "firmas_secret.txt",

    K_TPLPATH: "firmas.tmpl",
    K_DELIML:  "{{",
    K_DELIMR:  "}}",
    K_PAGEN:   10,
  }

  _Custom = _Config{}
)

// We need to populate [_AltPaths] to begin with.
func init() {
  _AltPaths = []string{}
  cfgDir, err := os.UserConfigDir()
  if err != nil { return }
  _AltPaths = append(_AltPaths,
    fpath.Join(cfgDir, FNAME_DEF),
    fpath.Join(cfgDir, _DIR_DEF, FNAME_DEF),
  )
}

/*
Loads the config from the provided `path`.

- If no path is provided, or `path` points to a nonexistent file, looks through
  [_AltPaths].
- If no config file is found, loads the [_Default] values.
- Will return an error on any FS error that is not [os.ErrNotExist], or if
  unmarshalling the config file produces any errors.
*/
func Load(path string) error {
  var data []byte
  var err  error

  // Here we attempt to read from a file, starting with the provided `path`, and
  // looking through [_AltPaths] if the former fails.
  paths := []string{ path }
  paths = append(paths, _AltPaths...)
  for _, p := range paths {
    data, err = os.ReadFile(p)
    if err != nil {
      if errors.Is(err, os.ErrNotExist) { continue } else { return err }
    }
    break
  }
  if err != nil {
    slog.Warn("Found no config files", "paths", paths)
    _Custom = _Default
    return nil
  }

  err = json.Unmarshal(data, &_Custom)
  if err != nil { return err }

  // We then iterate through [_Default]...,
  for key, defVal := range _Default {
    val, ok := _Custom[key]

    // ..., scanning for nonexistent keys...,
    if !ok { _Custom[key] = defVal; continue }

    // ..., parsing numbers without decimals as integers...,
    if vFloat, ok := val.(float64); ok {
      if vFloat - math.Floor(vFloat) == 0 {
        val = int(vFloat)
        _Custom[key] = val
      }
    }

    // ..., and checking for type mismatches between default and custom values.
    defType := refl.TypeOf(defVal)
    valType := refl.TypeOf(val)
    if valType != defType {
      slog.Warn("Config: invalid field type",
        "field", key, "expected", defType, "provided", valType,
      )
      _Custom[key] = defVal
    }
  }

  return nil
}

// Returns a list of keys from the config map, matched as having one of the
// suffixes listed in the [_PathSuffixes] slice.
func GetPathKeys() []string {
  pathKeys := []string{}
  for key := range _Default {
    isPathKey := slices.ContainsFunc(_PathSuffixes, func(suffix string) bool {
      return strings.HasSuffix(key, suffix)
    })
    if isPathKey { pathKeys = append(pathKeys, key) }
  }
  return pathKeys
}

// Returns a value paired to `key` in [_Default]; nil if there's
// none.
func Def(key string) any { return _Default[key] }

// Returns a value paired to `key` in [_Custom]; nil if there's none.
func Get(key string) any { return _Custom[key] }

// Sets a value `val` paired to `key` in [_Custom].
func Set(key string, val any) { _Custom[key] = val }
