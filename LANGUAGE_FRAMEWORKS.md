# Language & Framework Pattern Libraries

This document outlines the pattern libraries and examples generated for each language/framework combination.

## Branch Structure

### TypeScript Vanilla (`feature/typescript-vanilla`)
- **Hello World Webpage**: Static HTML/TS single page
- **REST API**: Express.js API server
- **Simple Portal**: Full-stack portal application

### TypeScript NextJS (`feature/typescript-nextjs`)
- **Hello World**: NextJS page with API route
- **REST API**: NextJS with API routes
- **Portal**: NextJS full-stack portal

### Go (`feature/go`)
- **Hello World**: Simple HTTP server
- **REST API**: Complete REST API with routing
- **Future**: gRPC, WebSocket patterns

### C# (`feature/csharp`)
- **Hello World**: Console + web server
- **REST API**: ASP.NET Core REST API
- **Future**: Entity Framework, MVC patterns

## Pattern Library Organization

Each branch contains:
```
patterns/
├── {language}/
│   ├── hello-world/
│   ├── rest-api/
│   └── {framework-specific}/
```

## Usage

Teams can:
1. Checkout the relevant branch for their language
2. Copy pattern files to their RationalAI patterns/ directory
3. Use the examples as templates for their projects

