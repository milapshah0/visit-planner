# Company Visit Planner

A full-stack, AI-powered internal tool to manage monthly travel schedules between a remote location (e.g., Nashik) and a central office branch (e.g., Bengaluru). 

This project aims to gracefully map out two-week blocks while optimizing around long weekends, company public holidays, and ad-hoc executive visits.

## Technology Stack
- **Backend**: Golang (`net/http`, `chi` router)
- **Database**: PostgreSQL (Docker container)
- **Frontend**: Vite + React
- **AI Brain**: Azure OpenAI Chatbot Integration (backend)
- **Documentation Engine**: DeepWiki-Open (AI-driven visual documentation gen)

## Quick Start (via `make`)

The easiest way to orchestrate the application is using the provided `Makefile`. Make sure you have Go, Node (v22), and Docker installed on your host machine.

### 1. Database Initialization
Spin up your PostgreSQL container in the background:
```bash
make db-up
```

After giving it 5-10 seconds to fully initialize, seed the database with the core tables (`holidays`, `trips`, `executive_visits`):
```bash
make db-init
```

### 2. Run the Platforms
In one terminal tab, start the Go backend server (port 8080):
```bash
make run-backend
```

In a second terminal tab, start the Vite development server (port 5173):
```bash
make run-frontend
```

## AI Configuration (Azure & DeepWiki)

### Azure OpenAI Chatbot Engine
To allow the chatbot to build dynamic trips, you will need to add a `.env` file to the root of your project:
```env
AZURE_OPENAI_API_KEY=your_key_here
AZURE_OPENAI_ENDPOINT=https://your-endpoint.openai.azure.com/
AZURE_OPENAI_DEPLOYMENT=gpt-4
```

### DeepWiki-Open Documentation Generation
We use DeepWiki-Open to automatically generate sequence diagrams and architecture wikis over this project! 
Since DeepWiki analyzes remote repositories, you must first push this project to an online host (e.g. GitHub).
Then, you can spin up DeepWiki-Open to link your Git repository and generate a beautiful code wiki!
If you have a docker instance running DeepWiki:
```bash
docker run -d -p 3000:3000 --env-file .env.deepwiki ghcr.io/asyncfuncai/deepwiki-open:latest
```
