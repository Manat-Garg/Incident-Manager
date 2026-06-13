
# Local Setup — Incident Manager (Simplified)

This guide helps you run the project locally with  **minimum steps**.

## Prerequisites

-   Git
    
-   Go (1.18+)
    
-   Node.js (18+ recommended)
    
-   Docker
    

----------

## 1. Clone the repo

```bash
git clone https://prod-gitlab.sprinklr.com/sre/incident-manager/incident-manager.git incident-manager
cd incident-manager
git checkout origin/review

```

----------

## 2. Setup environment variables

Use the provided example file:

```bash
cp .env.example .env

```

Update values in  `.env`  if needed.

----------

## 3. Start PostgreSQL (Docker only)

```bash
make db-up
```

----------

## 4. Run Backend (Go)

```bash
make run
```

Backend runs on:  
`http://localhost:8000`

----------

## 5. Run Frontend (React)

```bash
cd sprinklr-im-ui
npm install
npm run dev

```

Frontend runs on:  
`http://localhost:5173`

----------

## 6. Start local LLM for summary generation

Install and run Ollama locally, then pull the model used by the summary worker:

```bash
brew install ollama
ollama serve
ollama pull mistral:latest
```

Set the environment variables in `.env`:

```bash
OLLAMA_BASE_URL=http://localhost:11434
OLLAMA_MODEL=mistral:latest
```

## 7. Verify live summary generation end to end

1. Start the DB and services:
   ```bash
   make db-up
   make run
   ```
2. In another terminal, start the worker:
   ```bash
   cd sprinklr-im
   go run ./cmd/worker
   ```
3. Open the UI:
   ```bash
   cd sprinklr-im-ui
   npm install
   npm run dev
   ```
4. Create or open an incident, then add:
   - a note
   - a timeline update
   - a Jira comment (if Jira is configured)
   - an incident status update
5. Visit the incident summary tab and confirm the summary appears and refreshes.
6. To force a refresh, call the endpoint directly:
   ```bash
   curl -H "Authorization: Bearer <token>" http://localhost:8000/api/incidents/<incident-id>/summary
   ```

## 8. Done -

-   Frontend →  [http://localhost:5173](http://localhost:5173/)
    
-   Backend →  [http://localhost:8000](http://localhost:8000/)
    
-   DB → running in Docker
    