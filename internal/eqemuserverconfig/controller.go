package eqemuserverconfig

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Akkadius/spire/internal/http/routes"
	"github.com/Akkadius/spire/internal/spireconfig"
	"github.com/labstack/echo/v4"
)

type Controller struct {
	serverconfig *Config
}

func NewController(
	serverconfig *Config,
) *Controller {
	return &Controller{
		serverconfig: serverconfig,
	}
}

func (a *Controller) Routes() []*routes.Route {
	return []*routes.Route{
		routes.RegisterRoute(http.MethodGet, "admin/serverconfig", a.get, nil),
		routes.RegisterRoute(http.MethodGet, "admin/serverconfig/fields", a.fields, nil),
		routes.RegisterRoute(http.MethodPost, "admin/serverconfig", a.save, nil),
		routes.RegisterRoute(http.MethodGet, "admin/launcherconfig", a.getLauncherConfig, nil),
		routes.RegisterRoute(http.MethodPost, "admin/launcherconfig", a.saveLauncherConfig, nil),
		routes.RegisterRoute(http.MethodGet, "admin/questconfig", a.getQuestConfig, nil),
		routes.RegisterRoute(http.MethodPost, "admin/questconfig", a.saveQuestConfig, nil),
	}
}

func (a *Controller) get(c echo.Context) error {
	cfg, err := a.serverconfig.Get()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, cfg)
}

func (a *Controller) fields(c echo.Context) error {
	section := c.QueryParam("section")
	if section != "" && section != "discord" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Unknown config editor section"})
	}
	values, err := a.serverconfig.editableValues(section == "discord")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, values)
}

func (a *Controller) save(c echo.Context) error {
	var form struct {
		Changes []Change `json:"changes"`
	}
	d := json.NewDecoder(c.Request().Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&form); err != nil || form.Changes == nil || d.Decode(new(json.RawMessage)) != io.EOF {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Expected a changes array containing explicit field edits"})
	}
	if err := a.serverconfig.Apply(form.Changes); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errInvalidChange) {
			status = http.StatusBadRequest
		}
		if errors.Is(err, errConflict) {
			status = http.StatusConflict
		}
		return c.JSON(status, echo.Map{"error": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}

// Keep the launcher's existing HTTP field names for the UI and other clients.
var launcherFields = map[string]string{
	"runSharedMemory":             "run_shared_memory",
	"runLoginserver":              "run_loginserver",
	"runQueryServ":                "run_queryserv",
	"runUcs":                      "run_ucs",
	"minZoneProcesses":            "min_zone_processes",
	"deleteLogFilesOlderThanDays": "delete_log_files_older_than_days",
}

func (a *Controller) getLauncherConfig(c echo.Context) error {
	cfg, err := spireconfig.Load()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	o := cfg.Launcher
	return c.JSON(http.StatusOK, echo.Map{
		"runSharedMemory":             o.RunSharedMemory,
		"runLoginserver":              o.RunLoginserver,
		"runQueryServ":                o.RunQueryServ,
		"runUcs":                      o.RunUcs,
		"minZoneProcesses":            o.MinZoneProcesses,
		"deleteLogFilesOlderThanDays": o.DeleteLogFilesOlderThanDays,
		"staticZones":                 strings.Join(o.StaticZones, ","),
		"spireLauncherStart":          cfg.LauncherStart,
	})
}

func (a *Controller) saveLauncherConfig(c echo.Context) error {
	var form map[string]json.RawMessage
	if err := c.Bind(&form); err != nil || form == nil {
		return c.JSON(http.StatusBadRequest, "Expected launcher options")
	}
	patch := make(map[string]json.RawMessage)
	for wire, field := range launcherFields {
		if value, ok := form[wire]; ok {
			patch[field] = value
		}
	}
	if raw, ok := form["staticZones"]; ok {
		var csv *string
		if err := json.Unmarshal(raw, &csv); err != nil || csv == nil {
			return c.JSON(http.StatusBadRequest, "Expected comma-separated static zones")
		}
		zones, err := json.Marshal(strings.Split(*csv, ","))
		if err != nil {
			return err
		}
		patch["static_zones"] = zones
	}
	if err := spireconfig.SetLauncherOptions(patch); err != nil {
		if errors.Is(err, spireconfig.ErrInvalidOption) {
			return c.JSON(http.StatusBadRequest, err.Error())
		}
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return a.getLauncherConfig(c)
}

func (a *Controller) getQuestConfig(c echo.Context) error {
	cfg, err := spireconfig.Load()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, cfg.Quests)
}

func (a *Controller) saveQuestConfig(c echo.Context) error {
	var form struct {
		HotReload *bool `json:"hot_reload"`
	}
	if err := c.Bind(&form); err != nil || form.HotReload == nil {
		return c.JSON(http.StatusBadRequest, "Expected a boolean hot_reload setting")
	}
	if err := spireconfig.SetQuestHotReload(*form.HotReload); err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}
	return a.getQuestConfig(c)
}
