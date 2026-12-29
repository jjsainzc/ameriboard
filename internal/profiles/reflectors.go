package profiles

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"ameriboard/internal/echobridge"
	"ameriboard/internal/monitoring"
	"ameriboard/internal/reflectorlive"
	"ameriboard/internal/ysfreflector"

	"github.com/labstack/echo/v4"
)

// Los reflectores propios usan un modo de escucha por instancia: "reflector:<id>".
const reflectorLivePrefix = "reflector:"

var reflectorID = regexp.MustCompile(`^[0-9a-f]{12}$`)

func (h *Handler) SetYSFReflectors(manager *ysfreflector.Manager) {
	h.ownReflectors = manager
}

func (h *Handler) SetYSFReflectorsLive(relays *reflectorlive.Relays) {
	h.ownLive = relays
}

func (h *Handler) SetEchoLinkBridge(bridge *echobridge.Bridge) {
	h.echoBridge = bridge
}

func (h *Handler) echoLinkBridgeStatus(c echo.Context) error {
	if !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	if h.echoBridge == nil {
		return echo.ErrNotFound
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, h.echoBridge.Status())
}

func (h *Handler) saveEchoLinkBridge(c echo.Context) error {
	if !adminRequest(c) || !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	manager, err := h.reflectorManager()
	if err != nil {
		return err
	}
	if h.echoBridge == nil {
		return echo.ErrNotFound
	}
	var body struct {
		ReflectorID string `json:"reflectorId"`
	}
	if err := decodeBody(c, &body); err != nil {
		return echo.ErrBadRequest
	}
	if body.ReflectorID != "" && !slices.ContainsFunc(manager.List(), func(view ysfreflector.View) bool { return view.ID == body.ReflectorID }) {
		return echo.NewHTTPError(http.StatusNotFound, "Reflector no encontrado")
	}
	if err := h.echoBridge.Set(body.ReflectorID); err != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "No se pudo cambiar el puente: "+err.Error()).SetInternal(err)
	}
	c.Logger().Infof("Puente EchoLink: destino=%q", body.ReflectorID)
	return c.JSON(http.StatusOK, h.echoBridge.Status())
}

func (h *Handler) registerReflectors(group *echo.Group) {
	group.GET("/api/admin/echolink-bridge", h.echoLinkBridgeStatus)
	group.PUT("/api/admin/echolink-bridge", h.saveEchoLinkBridge)
	group.GET("/api/admin/reflectors", h.listReflectors)
	group.POST("/api/admin/reflectors", h.saveReflector)
	group.PUT("/api/admin/reflectors/:rid", h.saveReflector)
	group.DELETE("/api/admin/reflectors/:rid", h.deleteReflector)
	group.GET("/api/profiles/:id/reflectors", h.profileReflectors)
	group.POST("/api/profiles/:id/reflectors", h.profileSaveReflector)
	group.PUT("/api/profiles/:id/reflectors/:rid", h.profileSaveReflector)
	group.DELETE("/api/profiles/:id/reflectors/:rid", h.profileDeleteReflector)
	group.POST("/api/admin/reflectors/:rid/action", h.reflectorAction)
	group.POST("/api/profiles/:id/reflectors/:rid/action", h.profileReflectorAction)
	group.GET("/api/reflectors/:rid/listen-live", h.localReflectorLive)
	group.GET("/api/reflectors/:rid/listen-live/status", h.localReflectorLiveStatus)
	group.GET("/api/profiles/:id/reflectors/:rid/listen-live", h.profileReflectorLive)
	group.GET("/api/profiles/:id/reflectors/:rid/listen-live/status", h.profileReflectorLiveStatus)
}

func reflectorError(err error) error {
	switch {
	case errors.Is(err, ysfreflector.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, "Reflector no encontrado")
	case errors.Is(err, ysfreflector.ErrInvalid):
		return echo.NewHTTPError(http.StatusBadRequest, strings.TrimPrefix(err.Error(), ysfreflector.ErrInvalid.Error()+": "))
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pudo guardar el reflector").SetInternal(err)
	}
}

func (h *Handler) reflectorManager() (*ysfreflector.Manager, error) {
	if h.ownReflectors == nil {
		return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "El reflector YSF propio no está disponible; revisa el registro de Ameriboard")
	}
	return h.ownReflectors, nil
}

func (h *Handler) listReflectors(c echo.Context) error {
	// El navegador no envía Origin en un GET del mismo sitio: basta la sesión.
	if !h.authenticated(c) && !h.adminActionAuthorized(c) {
		return echo.ErrUnauthorized
	}
	manager, err := h.reflectorManager()
	if err != nil {
		return err
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, manager.List())
}

func (h *Handler) saveReflector(c echo.Context) error {
	if !h.adminActionAuthorized(c) {
		return echo.ErrUnauthorized
	}
	manager, err := h.reflectorManager()
	if err != nil {
		return err
	}
	var cfg ysfreflector.Config
	if err := decodeBody(c, &cfg); err != nil {
		return echo.ErrBadRequest
	}
	cfg.ID = c.Param("rid")
	view, err := manager.Save(cfg)
	if err != nil {
		return reflectorError(err)
	}
	return c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteReflector(c echo.Context) error {
	if !h.adminActionAuthorized(c) {
		return echo.ErrUnauthorized
	}
	manager, err := h.reflectorManager()
	if err != nil {
		return err
	}
	if err := manager.Delete(c.Param("rid")); err != nil {
		return reflectorError(err)
	}
	if h.echoBridge != nil && h.echoBridge.Status().ReflectorID == c.Param("rid") {
		if err := h.echoBridge.Set(""); err != nil {
			c.Logger().Errorf("No se pudo desactivar el puente EchoLink: %v", err)
		}
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) profileReflectors(c echo.Context) error {
	if !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	return h.proxyProfileReflectorRequest(c, http.MethodGet, nil)
}

func (h *Handler) profileSaveReflector(c echo.Context) error {
	if !adminRequest(c) || !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	var cfg ysfreflector.Config
	if err := decodeBody(c, &cfg); err != nil {
		return echo.ErrBadRequest
	}
	if rid := c.Param("rid"); rid != "" {
		if !reflectorID.MatchString(rid) {
			return echo.ErrNotFound
		}
		cfg.ID = rid
	}
	body, err := json.Marshal(cfg)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pudo preparar el reflector remoto").SetInternal(err)
	}
	return h.proxyProfileReflectorRequest(c, c.Request().Method, body)
}

func (h *Handler) profileDeleteReflector(c echo.Context) error {
	if !adminRequest(c) || !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	if !reflectorID.MatchString(c.Param("rid")) {
		return echo.ErrNotFound
	}
	return h.proxyProfileReflectorRequest(c, http.MethodDelete, nil)
}

func (h *Handler) proxyProfileReflectorRequest(c echo.Context, method string, body []byte) error {
	profiles, err := h.store.list()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pueden leer los perfiles").SetInternal(err)
	}
	for _, profile := range profiles {
		if profile.ID != c.Param("id") {
			continue
		}
		if profile.Password == "" {
			return echo.NewHTTPError(http.StatusBadGateway, "El perfil remoto requiere una contraseña de administrador")
		}
		path := profile.URL + "/api/admin/reflectors"
		if rid := c.Param("rid"); rid != "" {
			path += "/" + rid
		}
		req, err := http.NewRequestWithContext(c.Request().Context(), method, path, bytes.NewReader(body))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "Dirección del sitio inválida").SetInternal(err)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.SetBasicAuth("", profile.Password)
		response, err := h.client.Do(req)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "No se puede conectar al sitio remoto").SetInternal(err)
		}
		defer response.Body.Close()
		if method == http.MethodDelete && response.StatusCode == http.StatusNoContent {
			c.Response().Header().Set("Cache-Control", "no-store")
			return c.NoContent(http.StatusNoContent)
		}
		if response.StatusCode == http.StatusUnauthorized {
			// Un 401 cerraría la sesión local; además, las versiones anteriores no aceptan la contraseña aquí.
			return echo.NewHTTPError(http.StatusBadGateway, "El sitio remoto rechazó el acceso: actualiza su Ameriboard y revisa la contraseña de administrador guardada")
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, 64*1024+1))
		if err != nil || len(data) > 64*1024 || !json.Valid(data) {
			return echo.NewHTTPError(http.StatusBadGateway, "Respuesta inválida del sitio remoto")
		}
		status := response.StatusCode
		if status != http.StatusOK && status != http.StatusBadRequest && status != http.StatusNotFound {
			status = http.StatusBadGateway
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.Blob(status, echo.MIMEApplicationJSON, data)
	}
	return echo.ErrNotFound
}

func (h *Handler) reflectorAction(c echo.Context) error {
	if !h.adminActionAuthorized(c) {
		return echo.ErrUnauthorized
	}
	manager, err := h.reflectorManager()
	if err != nil {
		return err
	}
	var action ysfreflector.Action
	if err := decodeBody(c, &action); err != nil {
		return echo.ErrBadRequest
	}
	view, err := manager.Moderate(c.Param("rid"), action)
	if err != nil {
		return reflectorError(err)
	}
	if action.Action != "rules" {
		c.Logger().Infof("Reflector YSF %q: acción=%q indicativo=%q ip=%q estación=%q", view.Name, action.Action, action.Callsign, action.IP, action.Address)
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, view)
}

func (h *Handler) profileReflectorAction(c echo.Context) error {
	if !adminRequest(c) || !h.authenticated(c) {
		return echo.ErrUnauthorized
	}
	if !reflectorID.MatchString(c.Param("rid")) {
		return echo.ErrNotFound
	}
	var action ysfreflector.Action
	if err := decodeBody(c, &action); err != nil {
		return echo.ErrBadRequest
	}
	body, err := json.Marshal(action)
	if err != nil {
		return err
	}
	profiles, err := h.store.list()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pueden leer los perfiles").SetInternal(err)
	}
	for _, profile := range profiles {
		if profile.ID != c.Param("id") {
			continue
		}
		if profile.Password == "" {
			return echo.NewHTTPError(http.StatusBadGateway, "El perfil remoto requiere una contraseña de administrador")
		}
		req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodPost,
			profile.URL+"/api/admin/reflectors/"+c.Param("rid")+"/action", bytes.NewReader(body))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "Dirección del sitio inválida").SetInternal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth("", profile.Password)
		response, err := h.client.Do(req)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "No se puede conectar al sitio remoto").SetInternal(err)
		}
		defer response.Body.Close()
		data, err := io.ReadAll(io.LimitReader(response.Body, 64*1024))
		if err != nil || !json.Valid(data) {
			return echo.NewHTTPError(http.StatusBadGateway, "Respuesta inválida del sitio remoto")
		}
		status := response.StatusCode
		// Un 401 remoto no debe cerrar la sesión local.
		if status != http.StatusOK && status != http.StatusBadRequest && status != http.StatusNotFound {
			status = http.StatusBadGateway
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.Blob(status, echo.MIMEApplicationJSON, data)
	}
	return echo.ErrNotFound
}

func (h *Handler) localReflectorEnabled(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).YSF
	h.mu.Unlock()
	if !enabled || !reflectorID.MatchString(c.Param("rid")) {
		return echo.ErrNotFound
	}
	if h.ownLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live no está disponible")
	}
	return nil
}

func (h *Handler) localReflectorLive(c echo.Context) error {
	if err := h.localReflectorEnabled(c); err != nil {
		return err
	}
	return serveLive(c, h.ownLive.Source(c.Param("rid")))
}

func (h *Handler) localReflectorLiveStatus(c echo.Context) error {
	if err := h.localReflectorEnabled(c); err != nil {
		return err
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	// Cada oyente tiene su propia copia del audio, así que nunca hay una conexión compartida.
	return c.JSON(http.StatusOK, listenLiveStatus{UnsupportedMode: h.ownLive.UnsupportedMode(c.Param("rid"))})
}

func (h *Handler) profileReflectorLive(c echo.Context) error {
	if !reflectorID.MatchString(c.Param("rid")) {
		return echo.ErrNotFound
	}
	return h.profileLive(c, liveMode(reflectorLivePrefix+c.Param("rid")))
}

func (h *Handler) profileReflectorLiveStatus(c echo.Context) error {
	if !reflectorID.MatchString(c.Param("rid")) {
		return echo.ErrNotFound
	}
	return h.profileLiveStatus(c, liveMode(reflectorLivePrefix+c.Param("rid")))
}
