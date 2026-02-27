# 🏗️ CoreForge Registry

> The official component registry for [CoreForge CLI](https://github.com/longgoll/coreforge) — production-ready backend code blocks for Node.js, C#, and Go.

## 📦 What is this?

This repository contains the **registry data** for CoreForge:
- **manifest.json** — The main registry manifest consumed by the CLI
- **components/** — 18 reusable backend components (×3 stacks = 54 implementations)
- **blueprints/** — Composite workflows that bundle multiple components
- **templates/** — Project scaffolding templates for `forge init`

## 🗂️ Structure

```
coreforge-registry/
├── manifest.json              # Auto-generated — DO NOT edit directly
├── registry.json              # Core metadata (languages, foundations)
├── build_manifest.go          # Build script to merge all JSON files
├── components/
│   ├── *.json                 # Individual component metadata
│   ├── nodejs_express/        # Node.js implementations
│   ├── csharp_dotnet-webapi/  # C# implementations
│   └── golang_gin/            # Go implementations
├── blueprints/
│   └── blueprint-auth.json    # Auth flow blueprint
├── templates/
│   ├── nodejs_express.zip
│   ├── csharp_dotnet-webapi.zip
│   └── golang_gin.zip
└── .github/
    └── workflows/
        └── validate.yml       # CI: validate manifest + JSON syntax
```

## 📋 Available Components

| # | Component | Category | Description |
|---|-----------|----------|-------------|
| 1 | `error-handler` | middleware | Global error handler middleware |
| 2 | `logger` | middleware | Structured request/response logger |
| 3 | `jwt-auth` | auth | JWT authentication middleware |
| 4 | `cors` | middleware | CORS configuration |
| 5 | `rate-limiter` | middleware | Rate limiting middleware |
| 6 | `validation` | middleware | Request validation middleware |
| 7 | `env-config` | utility | Environment variable validation |
| 8 | `response-formatter` | utility | Standardized JSON responses |
| 9 | `not-found-handler` | middleware | 404 route handler |
| 10 | `health-check` | utility | Health/readiness endpoints |
| 11 | `password-hashing` | auth | Bcrypt password hashing |
| 12 | `security-headers` | middleware | Security headers (XSS, HSTS, CSP) |
| 13 | `rbac` | auth | Role-Based Access Control |
| 14 | `generate-otp` | auth | OTP generation & verification |
| 15 | `shutdown-handler` | utility | Graceful shutdown handler |
| 16 | `async-handler` | middleware | Async error wrapper (Express) |
| 17 | `swagger-docs` | documentation | Auto-generated API documentation |
| 18 | `pagination` | utility | Pagination utilities |

## 🎯 Blueprints

| Blueprint | Components Included | Description |
|-----------|-------------------|-------------|
| `blueprint-auth` | jwt-auth, password-hashing | Complete authentication flow |

## 🔧 Supported Stacks

| Language | Framework | Key |
|----------|-----------|-----|
| Node.js | Express | `nodejs_express` |
| C# (.NET) | Web API | `csharp_dotnet-webapi` |
| Go | Gin | `golang_gin` |

## 🛠️ Development

### Adding a new component

1. Create the implementation files in the appropriate stack directories
2. Create `components/<component-name>.json` with metadata
3. Run the build script to regenerate `manifest.json`:

```bash
go run build_manifest.go
```

4. Commit and push. The CI will automatically validate the manifest.

### Building manifest.json

The `manifest.json` file is auto-generated from individual JSON files. **Do not edit it directly.**

```bash
go run build_manifest.go
```

This merges:
- `registry.json` (languages, foundations, schema version)
- `components/*.json` (individual component metadata)
- `blueprints/*.json` (blueprint metadata)

### JSON Schema

Each component JSON file follows this structure:

```jsonc
{
    "description": "Component description",
    "category": "middleware|auth|utility|documentation",
    "tags": ["tag1", "tag2"],
    "implementations": {
        "nodejs_express": {
            "files": [
                { "url": "https://raw.githubusercontent.com/.../file.js", "target": "/path/in/project/file.js" }
            ],
            "dependencies": ["package-name"],
            "installCmd": "npm install package-name",
            "postInstall": "Instructions for the developer...",
            "requires": [],
            "conflicts": []
        }
    }
}
```

## 📄 License

MIT — See [CoreForge](https://github.com/longgoll/coreforge) for details.
