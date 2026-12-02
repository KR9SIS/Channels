package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
	"tailscale.com/tsnet"
)

type TailscaleService struct {
	tsSrv    *tsnet.Server
	httpSrv  *http.Server
	listener net.Listener
	ctx      context.Context
}

func (svc *TailscaleService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	svc.ctx = ctx
	svc.tsSrv = &tsnet.Server{
		Hostname:      "Channels",
		AuthKey:       os.Getenv("TS_AUTHKEY"),
		AdvertiseTags: []string{"tag:channels"},
		Ephemeral:     true,
	}
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		log.Printf("Can't read port env var: %d\n", port)
		return err
	}
	ln, err := svc.tsSrv.ListenService("svc:channels", tsnet.ServiceModeHTTP{
		HTTPS: true,
		Port:  uint16(port),
	})
	if err != nil {
		log.Printf("Can't start tsnet listener service: %v\n", err)
		return err
	}
	svc.listener = ln

	log.Printf("Listening on http://%v\n", ln.FQDN)

	target := &url.URL{
		Scheme: "http",
		Host:   "127.0.0.1:" + os.Getenv("PROXY_PORT"),
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	svc.httpSrv = &http.Server{
		Handler: proxy,
	}

	go func() {
		err := svc.httpSrv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Tailscale HTTP server stopped: %v\n", err)
		}
	}()
	return nil
}

func (svc *TailscaleService) ServiceShutdown() error {
	return svc.httpSrv.Shutdown(svc.ctx)
}
