package proxy

import (
        "bytes"
        "strings"
        "time"

        "github.com/valyala/fasthttp"
)

type Proxy struct {
        client        *fasthttp.LBClient
        upstreamURL   string
        isHTTPS       bool
        hostAddr      string
        rapidAPIHost  string
        rapidAPIKey   string
}

func New(upstreamURL string, maxConns int, rapidAPIHost, rapidAPIKey string) *Proxy {
        isHTTPS := strings.HasPrefix(upstreamURL, "https://")
        hostAddr := strings.TrimPrefix(upstreamURL, "https://")
        hostAddr = strings.TrimPrefix(hostAddr, "http://")
        
        if isHTTPS && !strings.Contains(hostAddr, ":") {
                hostAddr += ":443"
        } else if !isHTTPS && !strings.Contains(hostAddr, ":") {
                hostAddr += ":80"
        }

        client := &fasthttp.LBClient{
                Clients: []fasthttp.BalancingClient{
                        &fasthttp.HostClient{
                                Addr:                          hostAddr,
                                IsTLS:                         isHTTPS,
                                MaxConns:                      maxConns,
                                MaxIdleConnDuration:           90 * time.Second,
                                MaxConnDuration:               time.Hour,
                                ReadTimeout:                   30 * time.Second,
                                WriteTimeout:                  30 * time.Second,
                                MaxResponseBodySize:           10 * 1024 * 1024,
                                DisableHeaderNamesNormalizing: false,
                                DisablePathNormalizing:        false,
                        },
                },
                Timeout: 30 * time.Second,
        }

        return &Proxy{
                client:       client,
                upstreamURL:  upstreamURL,
                isHTTPS:      isHTTPS,
                hostAddr:     hostAddr,
                rapidAPIHost: rapidAPIHost,
                rapidAPIKey:  rapidAPIKey,
        }
}

func (p *Proxy) ProxyRequest(ctx *fasthttp.RequestCtx) error {
        req := fasthttp.AcquireRequest()
        resp := fasthttp.AcquireResponse()
        defer fasthttp.ReleaseRequest(req)
        defer fasthttp.ReleaseResponse(resp)

        ctx.Request.CopyTo(req)
        
        path := ctx.Path()
        newPath := path
        if bytes.HasPrefix(path, []byte("/v1/")) {
                newPath = path[3:]
        }
        
        req.URI().SetPathBytes(newPath)
        req.URI().SetQueryStringBytes(ctx.URI().QueryString())
        
        if p.isHTTPS {
                req.URI().SetScheme("https")
        } else {
                req.URI().SetScheme("http")
        }
        req.URI().SetHost(p.hostAddr)
        
        req.Header.Del("X-RapidAPI-Proxy-Secret")
        
        if p.rapidAPIHost != "" {
                req.Header.Set("X-RapidAPI-Host", p.rapidAPIHost)
        }
        if p.rapidAPIKey != "" {
                req.Header.Set("X-RapidAPI-Key", p.rapidAPIKey)
        }

        err := p.client.Do(req, resp)
        if err != nil {
                return err
        }

        resp.CopyTo(&ctx.Response)
        
        return nil
}

func (p *Proxy) ProxyWithRetry(ctx *fasthttp.RequestCtx, attempts int, minDelay, maxDelay time.Duration) error {
        var err error
        delay := minDelay

        for i := 0; i < attempts; i++ {
                err = p.ProxyRequest(ctx)
                if err == nil {
                        return nil
                }

                if i < attempts-1 {
                        time.Sleep(delay)
                        delay *= 2
                        if delay > maxDelay {
                                delay = maxDelay
                        }
                }
        }

        return err
}
