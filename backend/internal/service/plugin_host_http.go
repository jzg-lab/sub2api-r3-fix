package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
	hcplugin "github.com/hashicorp/go-plugin"
)

const (
	pluginHTTPGrantTTL = 24 * time.Hour
)

var errPluginHTTPBinding = errors.New("host HTTP binding unavailable or stale")

type pluginHTTPGrant struct {
	ctx         context.Context
	accountID   int64
	concurrency int
	method      string
	target      string
	host        string
	proxy       string
	identity    string
	profile     *tlsfingerprint.Profile
	expires     time.Time
	used        bool // guarded by pluginHostHTTP.mu
}

// Only single-use business grants are issued. No background probe can use the host transport.
type pluginHostHTTP struct {
	pluginv1.UnimplementedTransportPluginServer
	mu       sync.Mutex
	brokerID uint32
	business map[string]*pluginHTTPGrant
	upstream HTTPUpstream
	resolve  func(*Account) *tlsfingerprint.Profile
	runtime  *pluginRuntime
}

func (m *PluginManager) startHostHTTP(r *pluginRuntime) error {
	if r.installation.PluginKey != "lyunlong.codex.lb-cookie-pin" {
		return nil
	}
	supported := false
	for _, capability := range r.capabilities {
		supported = supported || capability == pluginv1.HostHTTPCapability
	}
	if !supported || r.broker == nil || m.httpUpstream == nil || m.tlsProfiles == nil ||
		m.rateLimitService == nil || m.rateLimitService.accountRepo == nil {
		return errors.New("plugin requires compatible host HTTP/TLS transport; no direct fallback")
	}
	host := &pluginHostHTTP{
		brokerID: r.broker.NextId(), business: make(map[string]*pluginHTTPGrant),
		upstream: m.httpUpstream, resolve: m.tlsProfiles.ResolveTLSProfile,
		runtime: r,
	}
	return host.start(r)
}

func (host *pluginHostHTTP) start(r *pluginRuntime) error {
	listener, err := r.broker.Accept(host.brokerID)
	if err != nil {
		return err
	}
	server := hcplugin.DefaultGRPCServer(nil)
	pluginv1.RegisterTransportPluginServer(server, host)
	r.hostHTTP, r.hostHTTPServer = host, server
	go func() { _ = server.Serve(listener) }()
	// Broker connection advertisements expire after five seconds. Establish
	// the persistent reverse connection now, not on the first business call.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	health, err := r.api.Health(pluginv1.WithHostHTTPBroker(pluginv1.WithLivenessHealth(ctx), host.brokerID), &pluginv1.HealthRequest{})
	if err != nil || health == nil || !health.Healthy {
		server.Stop()
		return errors.New("plugin host HTTP transport initialization failed")
	}
	return nil
}

func pluginHTTPToken() (string, error) {
	var value [32]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func (h *pluginHostHTTP) bind(ctx context.Context, req *http.Request, proxy string, account *Account) (pluginv1.HostHTTPBinding, error) {
	if req == nil || req.URL == nil || account == nil || h.resolve == nil ||
		account.ID <= 0 || account.Platform != PlatformOpenAI || account.Type != AccountTypeOAuth ||
		validateOpenAIAccountProxyRoute(account, proxy) != nil || ctx.Err() != nil {
		return pluginv1.HostHTTPBinding{}, errPluginHTTPBinding
	}
	requestToken, err := pluginHTTPToken()
	if err != nil {
		return pluginv1.HostHTTPBinding{}, err
	}
	// The v1 wire format requires a 64-character Probe field. Never register it as a grant.
	probeToken, err := pluginHTTPToken()
	if err != nil {
		return pluginv1.HostHTTPBinding{}, err
	}
	now := time.Now()
	grant := &pluginHTTPGrant{
		ctx: ctx, accountID: account.ID, concurrency: account.Concurrency,
		method: req.Method, target: req.URL.String(), host: req.Host, proxy: proxy,
		identity: pluginv1.ProbeIdentity(req.Header.Get("Authorization"), req.Header.Get("Chatgpt-Account-Id"), proxy),
		profile:  h.resolve(account).Clone(), expires: now.Add(pluginHTTPGrantTTL),
	}
	if grant.profile != nil {
		if err := grant.profile.Validate(); err != nil {
			return pluginv1.HostHTTPBinding{}, err
		}
	}
	h.mu.Lock()
	if len(h.business) >= 4096 {
		h.mu.Unlock()
		return pluginv1.HostHTTPBinding{}, errPluginHTTPBinding
	}
	h.business[requestToken] = grant
	h.mu.Unlock()
	context.AfterFunc(ctx, func() {
		h.mu.Lock()
		delete(h.business, requestToken)
		h.mu.Unlock()
	})
	return pluginv1.HostHTTPBinding{BrokerID: h.brokerID, Request: requestToken, Probe: probeToken}, nil
}

func (h *pluginHostHTTP) authorize(ctx context.Context, binding pluginv1.HostHTTPBinding, start *pluginv1.ForwardRequestStart) (*pluginHTTPGrant, error) {
	if binding.IsProbe || binding.BrokerID != h.brokerID || ctx.Err() != nil || start == nil || start.Platform != PlatformOpenAI || start.AccountType != AccountTypeOAuth {
		return nil, errPluginHTTPBinding
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	grant := h.business[binding.Request]
	if grant == nil || grant.used || grant.ctx.Err() != nil {
		return nil, errPluginHTTPBinding
	}
	headers := headersFromPlugin(start.Headers)
	if grant.target == "" || start.Url != grant.target || start.Method != grant.method || start.Host != grant.host ||
		start.AccountId != grant.accountID || int(start.AccountConcurrency) != grant.concurrency ||
		start.ProxyUrl != grant.proxy || !time.Now().Before(grant.expires) ||
		pluginv1.ProbeIdentity(headers.Get("Authorization"), headers.Get("Chatgpt-Account-Id"), start.ProxyUrl) != grant.identity {
		return nil, errPluginHTTPBinding
	}
	grant.used = true
	return grant, nil
}

func (h *pluginHostHTTP) Forward(stream pluginv1.TransportPlugin_ForwardServer) error {
	reject := func(code string, sent bool) error {
		return stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_Error{Error: &pluginv1.ForwardResponseError{
			Code: code, Message: "host HTTP transport rejected or interrupted", RequestSent: sent,
		}}})
	}
	binding, ok := pluginv1.ReadHostHTTPBinding(stream.Context())
	if !ok {
		return reject("HOST_HTTP_BINDING", false)
	}
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	grant, err := h.authorize(stream.Context(), binding, first.GetStart())
	if err != nil {
		return reject("HOST_HTTP_BINDING", false)
	}
	if h.runtime != nil {
		if !h.runtime.beginRequest() {
			return reject("HOST_HTTP_DRAINING", false)
		}
		defer h.runtime.finishRequest()
	}
	ctx, cancel := context.WithCancel(stream.Context())
	defer cancel()
	stop := context.AfterFunc(grant.ctx, cancel)
	defer stop()
	// Copy only bounded IDs from the authorized business grant.
	for _, key := range []ctxkey.Key{ctxkey.RequestID, ctxkey.ClientRequestID} {
		ctx = context.WithValue(ctx, key, ctxkey.TraceID(grant.ctx, key))
	}
	ctx = WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(ctx, HTTPUpstreamProfileOpenAIPlugin))
	start := first.GetStart()
	var reader io.ReadCloser = http.NoBody
	if start.HasBody {
		reader = newPluginHTTPRequestBody(ctx, stream)
		defer reader.Close()
	}
	request, err := http.NewRequestWithContext(ctx, start.Method, start.Url, reader)
	if err != nil {
		return reject("HOST_HTTP_REQUEST", false)
	}
	request.Header, request.Host = headersFromPlugin(start.Headers), start.Host
	request.ContentLength = start.ContentLength
	request.GetBody = nil
	if !start.HasBody {
		request.Body = http.NoBody
		request.ContentLength = 0
	}
	upstreamStarted := time.Now()
	response, err := h.upstream.DoWithTLS(request, grant.proxy, grant.accountID, grant.concurrency, grant.profile.Clone())
	if err != nil {
		return reject(pluginv1.HostHTTPFailureCode(err, ctx.Err(), false), true)
	}
	if response == nil || response.Body == nil {
		return reject("HOST_HTTP_UPSTREAM", true)
	}
	defer func() {
		cancel()
		_ = response.Body.Close()
	}()
	if err := stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_Start{Start: &pluginv1.ForwardResponseStart{
		StatusCode: int32(response.StatusCode), Status: response.Status, Protocol: response.Proto,
		ProtocolMajor: int32(response.ProtoMajor), ProtocolMinor: int32(response.ProtoMinor),
		Headers: headersToPlugin(response.Header), ContentLength: response.ContentLength,
	}}}); err != nil {
		return err
	}
	var received int64
	buffer := make([]byte, 32*1024)
	terminal := newPluginHTTPTerminalObserver(request, response)
	terminal.bind(request, upstreamStarted)
	eof := false
	defer func() { terminal.record(grant.accountID, response, eof, received) }()
	for {
		n, readErr := response.Body.Read(buffer)
		var tail []byte
		if n > 0 && terminal.write(buffer[:n]) && readErr == nil {
			tail, readErr = readPluginHTTPTerminalTail(response.Body, pluginHTTPTerminalDrainTime, grant.accountID, cancel)
		}
		if n > 0 {
			received += int64(n)
			if err := stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_BodyChunk{BodyChunk: append([]byte(nil), buffer[:n]...)}}); err != nil {
				return err
			}
			terminal.forwarded()
		}
		if len(tail) > 0 {
			received += int64(len(tail))
			if err := stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_BodyChunk{BodyChunk: tail}}); err != nil {
				return err
			}
		}
		if readErr == io.EOF {
			eof = true
			return stream.Send(&pluginv1.ForwardResponse{Frame: &pluginv1.ForwardResponse_End{End: &pluginv1.ForwardResponseEnd{BytesReceived: received}}})
		}
		if readErr != nil {
			return reject(pluginv1.HostHTTPFailureCode(readErr, ctx.Err(), true), true)
		}
	}
}

// A server Recv cannot be canceled independently of its RPC. Keep it off the
// HTTP body reader so cancellation/Close can unblock the transport immediately.
// Returning from Forward then cancels the RPC and releases any pending Recv.
func newPluginHTTPRequestBody(ctx context.Context, stream pluginv1.TransportPlugin_ForwardServer) io.ReadCloser {
	reader, writer := io.Pipe()
	stop := context.AfterFunc(ctx, func() { _ = writer.CloseWithError(ctx.Err()) })
	go func() {
		defer stop()
		_, err := io.Copy(writer, &pluginHTTPRequestFrames{stream: stream})
		_ = writer.CloseWithError(err)
	}()
	return reader
}

type pluginHTTPRequestFrames struct {
	stream pluginv1.TransportPlugin_ForwardServer
	chunk  []byte
	ended  bool
}

func (b *pluginHTTPRequestFrames) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(b.chunk) == 0 && !b.ended {
		frame, err := b.stream.Recv()
		if err == io.EOF {
			return 0, io.ErrUnexpectedEOF
		}
		if err != nil {
			return 0, err
		}
		if frame == nil {
			return 0, errors.New("missing request frame")
		}
		switch value := frame.Frame.(type) {
		case *pluginv1.ForwardRequest_BodyChunk:
			b.chunk = value.BodyChunk
		case *pluginv1.ForwardRequest_BodyEnd:
			if !value.BodyEnd {
				return 0, errors.New("invalid request end")
			}
			b.ended = true
		default:
			return 0, errors.New("unexpected request frame")
		}
	}
	if len(b.chunk) == 0 && b.ended {
		return 0, io.EOF
	}
	n := copy(p, b.chunk)
	b.chunk = b.chunk[n:]
	return n, nil
}
