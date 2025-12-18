# Xiaozhi Admin Frontend

Modern React + TypeScript + Vite frontend for the Xiaozhi Admin Dashboard.

## Development

### Prerequisites

- Node.js 18+ 
- npm or yarn

### Setup

```bash
# Install dependencies
npm install

# Start development server
npm run dev
```

The development server will run on `http://localhost:3000` and proxy API requests to `http://localhost:8080`.

### Build

```bash
# Build for production
npm run build
```

This will build the frontend and output files to the `../web` directory, which is served by the Go backend.

## Project Structure

```
frontend/
├── src/
│   ├── components/     # Reusable components
│   ├── pages/          # Page components
│   ├── utils/          # Utility functions
│   ├── App.tsx         # Main app component
│   └── main.tsx        # Entry point
├── index.html          # HTML template
├── package.json        # Dependencies
├── tsconfig.json       # TypeScript config
└── vite.config.ts      # Vite config
```

## Tech Stack

- **React 18** - UI library
- **TypeScript** - Type safety
- **Vite** - Build tool
- **Ant Design** - UI component library
- **React Router** - Routing
- **Axios** - HTTP client

## Development Workflow

1. Make changes in the `frontend/src` directory
2. Development server will hot-reload automatically
3. When ready, run `npm run build` to build for production
4. The built files will be in the `web` directory and served by the Go backend

