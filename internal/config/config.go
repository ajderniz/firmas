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

	K_PORT   = "port"
	K_ROUTE  = "route"

	K_QUIET  = "quiet"
	K_LOGDIR = "log-dir"

	K_DBPATH = "db-path"

	K_SECRET  = "secret"
	K_SECRETF = "secret-file"

	K_TPLPATH = "tpl-path"
	K_DELIML  = "delim-left"
	K_DELIMR  = "delim-right"
	K_PAGEN   = "page-size"
)

var (
	_Path =  ""

	_AltPaths []string

	_Default = _Config{
		K_PORT:  8080,
		K_ROUTE: "/",

		K_QUIET:  false,
		K_LOGDIR: "firmas_log",

		K_DBPATH: "firmas.db",

		K_SECRET:  "",
		K_SECRETF: "firmas_secret.txt",

		K_TPLPATH: "firmas.tmpl",
		K_DELIML:  "",
		K_DELIMR:  "",
		K_PAGEN:   10,
	}

	_Custom = _Config{}
)

func init() {
	_AltPaths = []string{}
	cfgDir, err := os.UserConfigDir()
	if err != nil { return }
	_AltPaths = append(_AltPaths,
		fpath.Join(cfgDir, FNAME_DEF),
		fpath.Join(cfgDir, _DIR_DEF, FNAME_DEF),
	)
}

func isPathKey(key string) bool {
	pathSuffixes := []string{ "-path", "-dir", "-file" }
	return slices.ContainsFunc(pathSuffixes, func(suffix string) bool {
		return strings.HasSuffix(key, suffix)
	})
}

func Load(path string) error {
	var data []byte
	var err  error

	paths := []string{ path }
	paths = append(paths, _AltPaths...)
	for _, p := range paths {
		data, err = os.ReadFile(p)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) { continue } else { return err }
		}
		_Path = p
		break
	}
	if err != nil {
		slog.Warn("Found no config files", "paths", paths)
		_Custom = _Default
		return nil
	}

	err = json.Unmarshal(data, &_Custom)
	if err != nil { return err }

	for key, defVal := range _Default {
		val, ok := _Custom[key]

		if !ok { _Custom[key] = defVal; continue }

		if vFloat, ok := val.(float64); ok {
			if vFloat - math.Floor(vFloat) == 0 {
				val = int(vFloat)
				_Custom[key] = val
			}
		}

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

func GetPathKeys() []string {
	pathKeys := []string{}
	for key := range _Default {
		if isPathKey(key) { pathKeys = append(pathKeys, key) }
	}
	return pathKeys
}

func Def(key string) any { return _Default[key] }
func Get(key string) any { return _Custom[key] }
func Set(key string, val any) { _Custom[key] = val }
