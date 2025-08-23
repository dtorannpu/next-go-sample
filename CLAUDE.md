# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Architecture

This is a Next.js + Go full-stack application using Connect RPC for communication between frontend and backend. The project structure follows a clear separation:

- **Frontend**: Next.js 15 with TypeScript, React 19, and Tailwind CSS located in `frontend/`
- **Backend**: Go HTTP server using Connect RPC for API services located in `backend/`
- **Protocol Definitions**: Protobuf definitions in `proto/` with code generation to both frontend and backend

### Key Architectural Components

- **Connect RPC Communication**: Frontend uses `@connectrpc/connect-web` to communicate with Go backend using `connectrpc.com/connect`
- **Protocol Buffers**: Shared API definitions in `proto/task/v1/task.proto` generate TypeScript and Go code
- **Code Generation**: Buf generates client/server code to `frontend/src/gen/` and `backend/gen/` respectively

## Development Commands

### Frontend (from `frontend/` directory)
- `npm run dev` - Start development server with Turbopack
- `npm run build` - Build production application
- `npm run start` - Start production server
- `npm run lint` - Run ESLint
- `npm run format` - Format code with Prettier

### Backend (from `backend/` directory)
- `go run cmd/server/main.go` - Start Go server on localhost:8080
- `go mod tidy` - Clean up dependencies

### Protocol Buffer Generation (from `proto/` directory)
- `buf generate` - Generate TypeScript and Go code from protobuf definitions

## Required Tools Setup

Before development, install these global tools:

```bash
npm install -g @bufbuild/protoc-gen-es
go install github.com/bufbuild/buf/cmd/buf@latest
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
```

## Development Workflow

1. Start backend server: `cd backend && go run cmd/server/main.go`
2. Start frontend development server: `cd frontend && npm run dev`
3. Frontend runs on http://localhost:3000, backend on http://localhost:8080
4. When modifying protobuf files, regenerate code with `cd proto && buf generate`

## Project Structure Details

- **Generated Code**: Never edit files in `backend/gen/` or `frontend/src/gen/` - these are auto-generated from protobuf definitions
- **CORS Configuration**: Backend allows requests from localhost:3000 for development
- **Client Hook**: Frontend uses `useClient` hook from `hooks/useCleint.ts` to create Connect RPC clients
- **API Services**: Backend implements TaskService with CreateTask and GetTask endpoints

## Code Standards

- Frontend uses ESLint with Prettier for code formatting
- Go backend follows standard Go formatting conventions
- Protobuf files use buf linting standards