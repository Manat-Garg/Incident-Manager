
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

## 6. Done -

-   Frontend →  [http://localhost:5173](http://localhost:5173/)
    
-   Backend →  [http://localhost:8000](http://localhost:8000/)
    
-   DB → running in Docker
    