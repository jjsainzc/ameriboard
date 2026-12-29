package profiles

/**
 * Este archivo contiene controladores y funciones auxiliares para gestionar
 * el estado y la transmisión de audio del servicio Listen-live en los perfiles.
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ameriboard/internal/monitoring"
	"ameriboard/internal/reflectorlive"

	"github.com/labstack/echo/v4"
)

type listenLiveStatus struct {
	Active          bool `json:"active"`
	UnsupportedMode bool `json:"unsupportedMode,omitempty"`
}

type liveMode string

const (
	echoLive     liveMode = "echo"
	nxdnLive     liveMode = "nxdn"
	ysfLive      liveMode = "ysf"
	pysfLive     liveMode = "pysf"
	dvSwitchLive liveMode = "dvswitch"
)

func (h *Handler) localListenLiveStatus(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).EchoLink
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.listenLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live no está disponible")
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, listenLiveStatus{Active: h.listenLive.Station() != ""})
}

func (h *Handler) profileListenLiveStatus(c echo.Context) error {
	return h.profileLiveStatus(c, echoLive)
}

func (h *Handler) localNXDNLiveStatus(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).NXDN
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.nxdnLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live NXDN no está disponible")
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, listenLiveStatus{Active: h.nxdnLive.Active()})
}

func (h *Handler) profileNXDNLiveStatus(c echo.Context) error {
	return h.profileLiveStatus(c, nxdnLive)
}

func (h *Handler) localYSFLiveStatus(c echo.Context) error {
	return h.localYSFStatus(c, h.ysfLive, "YSF")
}

func (h *Handler) localPYSFLiveStatus(c echo.Context) error {
	return h.localYSFStatus(c, h.pysfLive, "pYSF")
}

func (h *Handler) localYSFStatus(c echo.Context, service *reflectorlive.Service, label string) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).YSF
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if service == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live "+label+" no está disponible")
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, listenLiveStatus{Active: service.Active(), UnsupportedMode: service.UnsupportedMode()})
}

func (h *Handler) profileYSFLiveStatus(c echo.Context) error {
	return h.profileLiveStatus(c, ysfLive)
}

func (h *Handler) profilePYSFLiveStatus(c echo.Context) error {
	return h.profileLiveStatus(c, pysfLive)
}

func (h *Handler) localDVSwitchLiveStatus(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).DVSwitch
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.dvSwitchLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live DVSwitch no está disponible")
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, listenLiveStatus{Active: h.dvSwitchLive.Active()})
}

func (h *Handler) profileDVSwitchLiveStatus(c echo.Context) error {
	return h.profileLiveStatus(c, dvSwitchLive)
}

func livePath(mode liveMode) string {
	if id, own := strings.CutPrefix(string(mode), reflectorLivePrefix); own {
		return "/api/reflectors/" + id + "/listen-live"
	}
	switch mode {
	case nxdnLive:
		return "/api/nxdn-listen-live"
	case ysfLive:
		return "/api/ysf-listen-live"
	case pysfLive:
		return "/api/pysf-listen-live"
	case dvSwitchLive:
		return "/api/dvswitch-listen-live"
	default:
		return "/api/listen-live"
	}
}

func liveEnabled(options monitoring.Options, mode liveMode) bool {
	if strings.HasPrefix(string(mode), reflectorLivePrefix) {
		return options.YSF
	}
	switch mode {
	case nxdnLive:
		return options.NXDN
	case ysfLive, pysfLive:
		return options.YSF
	case dvSwitchLive:
		return options.DVSwitch
	default:
		return options.EchoLink
	}
}

func (h *Handler) profileLiveStatus(c echo.Context, mode liveMode) error {
	profiles, err := h.store.list()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pueden leer los perfiles").SetInternal(err)
	}
	for _, profile := range profiles {
		if profile.ID != c.Param("id") || (!profile.Visible && !h.authenticated(c)) {
			continue
		}
		if !liveEnabled(monitoring.Resolve(profile.Monitoring), mode) {
			return echo.ErrNotFound
		}
		req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, profile.URL+livePath(mode)+"/status", nil)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "Dirección del sitio inválida").SetInternal(err)
		}
		response, err := h.client.Do(req)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "No se puede consultar el estado de escucha remoto").SetInternal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return echo.NewHTTPError(http.StatusBadGateway, fmt.Sprintf("El estado de escucha remoto respondió con código %d", response.StatusCode))
		}
		var status struct {
			Active          *bool `json:"active"`
			UnsupportedMode *bool `json:"unsupportedMode"`
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, 4097))
		if err != nil || len(data) > 4096 || json.Unmarshal(data, &status) != nil || status.Active == nil {
			return echo.NewHTTPError(http.StatusBadGateway, "Respuesta de estado de escucha remoto inválida")
		}
		c.Response().Header().Set("Cache-Control", "no-store")
		return c.JSON(http.StatusOK, listenLiveStatus{Active: *status.Active, UnsupportedMode: status.UnsupportedMode != nil && *status.UnsupportedMode})
	}
	return echo.ErrNotFound
}

func liveHeaders(c echo.Context) {
	c.Response().Header().Set("Content-Type", "application/octet-stream")
	c.Response().Header().Set("Cache-Control", "no-store")
	c.Response().Header().Set("X-Accel-Buffering", "no")
}

func (h *Handler) localListenLive(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).EchoLink
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.listenLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live no está disponible; comprueba TLB y el registro de Ameriboard")
	}
	return serveLive(c, h.listenLive)
}

func (h *Handler) localNXDNLive(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).NXDN
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.nxdnLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live NXDN no está disponible")
	}
	return serveLive(c, h.nxdnLive)
}

func (h *Handler) localYSFLive(c echo.Context) error {
	return h.localYSFStream(c, h.ysfLive, "YSF")
}

func (h *Handler) localPYSFLive(c echo.Context) error {
	return h.localYSFStream(c, h.pysfLive, "pYSF")
}

func (h *Handler) localDVSwitchLive(c echo.Context) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).DVSwitch
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if h.dvSwitchLive == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live DVSwitch no está disponible")
	}
	return serveLive(c, h.dvSwitchLive)
}

func (h *Handler) localYSFStream(c echo.Context, service *reflectorlive.Service, label string) error {
	h.mu.Lock()
	enabled := monitoring.Resolve(h.mainSettings.Monitoring).YSF
	h.mu.Unlock()
	if !enabled {
		return echo.ErrNotFound
	}
	if service == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Listen Live "+label+" no está disponible")
	}
	return serveLive(c, service)
}

type liveService interface {
	Subscribe(context.Context) (<-chan []byte, func(), error)
}

func serveLive(c echo.Context, service liveService) error {
	audio, stop, err := service.Subscribe(c.Request().Context())
	if err != nil {
		c.Logger().Errorf("Listen Live: %v", err)
		return echo.NewHTTPError(http.StatusServiceUnavailable, "No se pudo iniciar Listen Live").SetInternal(err)
	}
	defer stop()
	liveHeaders(c)
	c.Response().WriteHeader(http.StatusOK)
	c.Response().Flush()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	lastAudio := time.Now()
	silence := make([]byte, 320)
	for {
		select {
		case data, ok := <-audio:
			if !ok {
				return nil
			}
			lastAudio = time.Now()
			if _, err := c.Response().Write(data); err != nil {
				return err
			}
			c.Response().Flush()
		case <-ticker.C:
			if time.Since(lastAudio) >= time.Second {
				// Keep silent streams flowing so proxies can detect a disconnected listener.
				if _, err := c.Response().Write(silence); err != nil {
					return err
				}
				c.Response().Flush()
			}
		case <-c.Request().Context().Done():
			return nil
		}
	}
}

func (h *Handler) profileListenLive(c echo.Context) error {
	return h.profileLive(c, echoLive)
}

func (h *Handler) profileNXDNLive(c echo.Context) error {
	return h.profileLive(c, nxdnLive)
}

func (h *Handler) profileYSFLive(c echo.Context) error {
	return h.profileLive(c, ysfLive)
}

func (h *Handler) profilePYSFLive(c echo.Context) error {
	return h.profileLive(c, pysfLive)
}

func (h *Handler) profileDVSwitchLive(c echo.Context) error {
	return h.profileLive(c, dvSwitchLive)
}

func (h *Handler) profileLive(c echo.Context, mode liveMode) error {
	profiles, err := h.store.list()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pueden leer los perfiles").SetInternal(err)
	}
	for _, profile := range profiles {
		if profile.ID != c.Param("id") || (!profile.Visible && !h.authenticated(c)) {
			continue
		}
		if !liveEnabled(monitoring.Resolve(profile.Monitoring), mode) {
			return echo.ErrNotFound
		}
		req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, profile.URL+livePath(mode), nil)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "Dirección del sitio inválida").SetInternal(err)
		}
		client := *h.client
		client.Timeout = 0
		response, err := client.Do(req)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadGateway, "No se puede conectar al audio remoto").SetInternal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return echo.NewHTTPError(http.StatusBadGateway, fmt.Sprintf("El audio remoto respondió con código %d", response.StatusCode))
		}
		liveHeaders(c)
		c.Response().WriteHeader(http.StatusOK)
		c.Response().Flush()
		buf := make([]byte, 3200)
		for {
			n, err := response.Body.Read(buf)
			if n > 0 {
				if _, writeErr := c.Response().Write(buf[:n]); writeErr != nil {
					return writeErr
				}
				c.Response().Flush()
			}
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		}
	}
	return echo.ErrNotFound
}
