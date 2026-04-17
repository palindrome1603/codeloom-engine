package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"codeloom-engine/provider"
	"codeloom-engine/provider/augment"
	"codeloom-engine/provider/grok"
	"codeloom-engine/provider/ollama"
	"codeloom-engine/provider/openai"
	"codeloom-engine/server"
)

func main() {
	fmt.Println("🧬 Codeloom - AI Code Assistant")
	fmt.Println("================================")

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Get database path from environment or use default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "codeloom.db"
	}

	// Determine which provider to use
	var prov provider.Provider
	providerType := os.Getenv("PROVIDER")

	if providerType == "" {
		providerType = "openai" // Default to OpenAI (changed from ollama)
	}

	switch providerType {
	case "augment":
		apiKey := os.Getenv("AUGMENT_API_KEY")
		if apiKey == "" {
			log.Fatal("❌ AUGMENT_API_KEY environment variable not set")
		}
		prov = augment.New(apiKey)
		fmt.Println("🚀 Using Augment provider")

	case "openai":
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			log.Fatal("❌ OPENAI_API_KEY environment variable not set")
		}
		prov = openai.New(apiKey)
		fmt.Println("🤖 Using OpenAI provider (gpt-4o - best for code generation)")

	case "grok":
		apiKey := os.Getenv("GROK_API_KEY")
		if apiKey == "" {
			log.Fatal("❌ GROK_API_KEY environment variable not set")
		}
		prov = grok.New(apiKey)
		fmt.Println("🚀 Using Grok provider (xAI)")

	case "ollama":
		model := os.Getenv("OLLAMA_MODEL")
		if model == "" {
			model = "llama3.1" // Default model
		}
		ollamaURL := os.Getenv("OLLAMA_URL")
		if ollamaURL != "" {
			prov = ollama.NewWithURL(ollamaURL, model)
		} else {
			prov = ollama.New(model)
		}
		fmt.Printf("🦙 Using Ollama provider (model: %s)\n", model)

	default:
		log.Fatalf("❌ Unknown provider: %s (use 'augment', 'openai', 'grok', or 'ollama')", providerType)
	}

	// Create server
	srv, err := server.New(server.Config{
		Port:     port,
		DBPath:   dbPath,
		Provider: prov,
	})
	if err != nil {
		log.Fatalf("❌ Failed to create server: %v", err)
	}
	defer srv.Close()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n🛑 Shutting down gracefully...")
		srv.Close()
		os.Exit(0)
	}()

	// Start server
	fmt.Println("\n✅ Server initialized successfully")
	fmt.Println("\n📝 Usage:")
	fmt.Println("  1. Open http://localhost:" + port + " in your browser")
	fmt.Println("  2. Create a session")
	fmt.Println("  3. Start chatting with the AI!")
	fmt.Println("\n💡 API Endpoints:")
	fmt.Println("  POST /api/sessions/create - Create a session")
	fmt.Println("  GET  /api/sessions - List sessions")
	fmt.Println("  GET  /api/sessions/{id}/messages - Get messages")
	fmt.Println("  POST /api/prompt - Send a prompt")
	fmt.Println("  WS   /ws - WebSocket connection")
	fmt.Println("")

	if err := srv.Start(); err != nil {
		log.Fatalf("❌ Server error: %v", err)
	}
}
