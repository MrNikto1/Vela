package bootstrap

import (
	"context"
	"log"

	"github.com/vela-platform/config-service/internal/domain/entities"
	"github.com/vela-platform/config-service/internal/domain/interfaces"
)

func SeedDefaults(ctx context.Context, store interfaces.ConfigRepository) {
	if err := seedInstances(ctx, store); err != nil {
		log.Printf("warning: seed instances: %v", err)
	}
	log.Println("default configuration seeded")
}

func seedInstances(ctx context.Context, store interfaces.ConfigRepository) error {
	for _, params := range defaultInstanceParams() {
		inst, err := entities.NewServiceInstance(params)
		if err != nil {
			return err
		}
		if err := store.UpsertInstance(ctx, inst); err != nil {
			return err
		}
	}
	return nil
}

func defaultInstanceParams() []entities.ServiceInstanceParams {
	return []entities.ServiceInstanceParams{
		{
			Name: "auth-service", DisplayName: "Authentication Service", Version: "1.0.0",
			Host: "auth-service", Port: 8080, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
			Endpoints: []entities.Endpoint{
				entities.NewEndpoint("/api/v1/auth/login", []string{"POST"}, false),
				entities.NewEndpoint("/api/v1/auth/register", []string{"POST"}, false),
				entities.NewEndpoint("/api/v1/auth/verify", []string{"POST"}, true),
				entities.NewEndpoint("/api/v1/auth/federate/google", []string{"GET"}, false),
				entities.NewEndpoint("/api/v1/auth/federate/github", []string{"GET"}, false),
			},
		},
		{
			Name: "chat-service", DisplayName: "Chat Service", Version: "1.0.0",
			Host: "chat-service", Port: 8081, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
			Endpoints: []entities.Endpoint{
				entities.NewEndpoint("/api/v1/chat", []string{"GET", "POST"}, true),
				entities.NewEndpoint("/ws", []string{"GET"}, true),
			},
		},
		{
			Name: "voice-video-service", DisplayName: "Voice & Video Service", Version: "1.0.0",
			Host: "voice-video-service", Port: 8082, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
			Endpoints: []entities.Endpoint{
				entities.NewEndpoint("/api/v1/calls", []string{"POST"}, true),
				entities.NewEndpoint("/api/v1/calls/e2e/keys", []string{"POST", "GET"}, true),
				entities.NewEndpoint("/ws/signal", []string{"GET"}, true),
			},
		},
		{
			Name: "user-profile-service", DisplayName: "User Profile Service", Version: "1.0.0",
			Host: "user-profile-service", Port: 8083, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
			Endpoints: []entities.Endpoint{
				entities.NewEndpoint("/api/v1/users", []string{"GET", "PUT"}, true),
				entities.NewEndpoint("/api/v1/users/search", []string{"GET"}, true),
			},
		},
		{
			Name: "notification-service", DisplayName: "Notification Service", Version: "1.0.0",
			Host: "notification-service", Port: 8084, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
		},
		{
			Name: "analytics-service", DisplayName: "Analytics Service", Version: "1.0.0",
			Host: "analytics-service", Port: 8085, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
		},
		{
			Name: "api-gateway", DisplayName: "API Gateway", Version: "1.0.0",
			Host: "api-gateway", Port: 8086, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
		},
		{
			Name: "config-service", DisplayName: "Configuration Service", Version: "1.0.0",
			Host: "config-service", Port: 8090, Protocol: entities.ProtocolHTTP,
			HealthPath: "/api/health", Enabled: true,
		},
	}
}
