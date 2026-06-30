package entities

import (
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strings"

	"github.com/vela-platform/config-service/internal/domain/errors"
)

type Protocol string

const (
	ProtocolHTTP Protocol = "http"
	ProtocolWS   Protocol = "ws"
	ProtocolGRPC Protocol = "grpc"
	ProtocolAMQP Protocol = "amqp"
	ProtocolTCP  Protocol = "tcp"
	ProtocolUDP  Protocol = "udp"
)

type ServiceInstance struct {
	name        string
	displayName string
	version     string
	host        string
	port        int
	protocol    Protocol
	healthPath  string
	endpoints   []Endpoint
	metadata    map[string]string
	enabled     bool
}

type Endpoint struct {
	path      string
	methods   []string
	auth      bool
	rateLimit int
}

type ServiceInstanceParams struct {
	Name        string
	DisplayName string
	Version     string
	Host        string
	Port        int
	Protocol    Protocol
	HealthPath  string
	Endpoints   []Endpoint
	Metadata    map[string]string
	Enabled     bool
}

func NewServiceInstance(params ServiceInstanceParams) (*ServiceInstance, error) {
	var errs []string

	if params.Name == "" {
		errs = append(errs, "name is required")
	}
	if params.Host == "" {
		errs = append(errs, "host is required")
	}
	if params.Port < 1 || params.Port > 65535 {
		errs = append(errs, "port must be between 1 and 65535")
	}
	if params.Protocol != "" {
		valid := false
		for _, p := range []Protocol{ProtocolHTTP, ProtocolWS, ProtocolGRPC, ProtocolAMQP, ProtocolTCP, ProtocolUDP} {
			if params.Protocol == p {
				valid = true
				break
			}
		}
		if !valid {
			errs = append(errs, fmt.Sprintf("unsupported protocol: %s", params.Protocol))
		}
	}

	if errs != nil {
		return nil, errors.ValidationError{Message: strings.Join(errs, "; ")}
	}

	if params.Protocol == "" {
		params.Protocol = ProtocolHTTP
	}

	return &ServiceInstance{
		name:        params.Name,
		displayName: params.DisplayName,
		version:     params.Version,
		host:        params.Host,
		port:        params.Port,
		protocol:    params.Protocol,
		healthPath:  params.HealthPath,
		endpoints:   params.Endpoints,
		metadata:    params.Metadata,
		enabled:     params.Enabled,
	}, nil
}

func (s *ServiceInstance) Name() string               { return s.name }
func (s *ServiceInstance) DisplayName() string        { return s.displayName }
func (s *ServiceInstance) Version() string            { return s.version }
func (s *ServiceInstance) Host() string               { return s.host }
func (s *ServiceInstance) Port() int                  { return s.port }
func (s *ServiceInstance) Protocol() Protocol         { return s.protocol }
func (s *ServiceInstance) HealthPath() string         { return s.healthPath }
func (s *ServiceInstance) Endpoints() []Endpoint      { return s.endpoints }
func (s *ServiceInstance) Metadata() map[string]string { return s.metadata }
func (s *ServiceInstance) Enabled() bool               { return s.enabled }

func (s *ServiceInstance) Address() string {
	return net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port))
}

func (s *ServiceInstance) HealthURL() string {
	if s.healthPath == "" {
		return fmt.Sprintf("%s://%s/health", s.protocol, s.Address())
	}
	return fmt.Sprintf("%s://%s%s", s.protocol, s.Address(), s.healthPath)
}

func (s *ServiceInstance) Enable()  { s.enabled = true }
func (s *ServiceInstance) Disable() { s.enabled = false }

func (s *ServiceInstance) SetDisplayName(name string) { s.displayName = name }
func (s *ServiceInstance) SetVersion(v string)        { s.version = v }

func (s *ServiceInstance) AddEndpoint(ep Endpoint) {
	for i, e := range s.endpoints {
		if e.path == ep.path {
			s.endpoints[i] = ep
			return
		}
	}
	s.endpoints = append(s.endpoints, ep)
}

func (s *ServiceInstance) RemoveEndpoint(path string) {
	for i, e := range s.endpoints {
		if e.path == path {
			s.endpoints = append(s.endpoints[:i], s.endpoints[i+1:]...)
			return
		}
	}
}

func (s *ServiceInstance) SetMetadata(key, value string) {
	if s.metadata == nil {
		s.metadata = make(map[string]string)
	}
	s.metadata[key] = value
}

func (s *ServiceInstance) Validate() error {
	var errs []string
	if s.name == "" {
		errs = append(errs, "name is required")
	}
	if s.host == "" {
		errs = append(errs, "host is required")
	}
	if s.port < 1 || s.port > 65535 {
		errs = append(errs, "port must be between 1 and 65535")
	}
	for _, ep := range s.endpoints {
		if ep.path == "" {
			errs = append(errs, "endpoint path is required")
		}
		if len(ep.methods) == 0 {
			errs = append(errs, fmt.Sprintf("endpoint %s: at least one HTTP method is required", ep.path))
		}
	}
	if errs != nil {
		return errors.ValidationError{Message: strings.Join(errs, "; ")}
	}
	return nil
}

var validNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func IsValidServiceName(name string) bool {
	return validNameRegex.MatchString(name)
}

// --- Endpoint constructors ---

func NewEndpoint(path string, methods []string, auth bool) Endpoint {
	return Endpoint{
		path:    path,
		methods: methods,
		auth:    auth,
	}
}

func NewEndpointWithRateLimit(path string, methods []string, auth bool, rateLimit int) Endpoint {
	return Endpoint{
		path:      path,
		methods:   methods,
		auth:      auth,
		rateLimit: rateLimit,
	}
}

func (e Endpoint) Path() string      { return e.path }
func (e Endpoint) Methods() []string  { return e.methods }
func (e Endpoint) Auth() bool         { return e.auth }
func (e Endpoint) RateLimit() int     { return e.rateLimit }

func (e Endpoint) SupportsMethod(method string) bool {
	for _, m := range e.methods {
		if strings.EqualFold(m, method) {
			return true
		}
	}
	return false
}

// --- JSON-friendly serialization (backward compat with store) ---

type serviceInstanceJSON struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"displayName"`
	Version     string            `json:"version"`
	Host        string            `json:"host"`
	Port        int               `json:"port"`
	Protocol    Protocol          `json:"protocol"`
	HealthPath  string            `json:"healthPath,omitempty"`
	Endpoints   []endpointJSON    `json:"endpoints,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Enabled     bool              `json:"enabled"`
}

type endpointJSON struct {
	Path      string   `json:"path"`
	Methods   []string `json:"methods"`
	Auth      bool     `json:"auth"`
	RateLimit int      `json:"rateLimit,omitempty"`
}

func (s ServiceInstance) MarshalJSON() ([]byte, error) {
	eps := make([]endpointJSON, len(s.endpoints))
	for i, ep := range s.endpoints {
		eps[i] = endpointJSON{
			Path:      ep.path,
			Methods:   ep.methods,
			Auth:      ep.auth,
			RateLimit: ep.rateLimit,
		}
	}
	return json.Marshal(serviceInstanceJSON{
		Name:        s.name,
		DisplayName: s.displayName,
		Version:     s.version,
		Host:        s.host,
		Port:        s.port,
		Protocol:    s.protocol,
		HealthPath:  s.healthPath,
		Endpoints:   eps,
		Metadata:    s.metadata,
		Enabled:     s.enabled,
	})
}

func (s *ServiceInstance) UnmarshalJSON(data []byte) error {
	var j serviceInstanceJSON
	if err := json.Unmarshal(data, &j); err != nil {
		return err
	}
	s.name = j.Name
	s.displayName = j.DisplayName
	s.version = j.Version
	s.host = j.Host
	s.port = j.Port
	s.protocol = j.Protocol
	s.healthPath = j.HealthPath
	s.metadata = j.Metadata
	s.enabled = j.Enabled
	s.endpoints = make([]Endpoint, len(j.Endpoints))
	for i, ep := range j.Endpoints {
		s.endpoints[i] = Endpoint{
			path:      ep.Path,
			methods:   ep.Methods,
			auth:      ep.Auth,
			rateLimit: ep.RateLimit,
		}
	}
	return nil
}
