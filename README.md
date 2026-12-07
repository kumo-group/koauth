# Kumo-Admin

<div align="center">
  <img src="assets/logo.png" width="300" height="300" />
</div>

## 1. Project Notice

### 1.1 Project Origin

Kumo-Admin is an internal administration system developed by Kumo based on [Gin-Vue-Admin](https://github.com/flipped-aurora/gin-vue-admin).

The original source code and intellectual property rights of Gin-Vue-Admin belong to their respective rights holders. Kumo does not claim to be the author of Gin-Vue-Admin or to own the original work.

Kumo-Admin is an independently maintained project and is not an official product or distribution of Gin-Vue-Admin.

### 1.2 Scope of Use

Kumo-Admin is intended for internal use within Kumo.

Without prior authorization from Kumo, no individual or organization may publish, distribute, resell, sublicense, or otherwise make this project available to external parties.

Access to or use of Kumo-Admin does not grant any independent license or sublicense to Gin-Vue-Admin or any other third-party software included in the project.

For the original Gin-Vue-Admin project, please refer to its official repository:

- [Gin-Vue-Admin](https://github.com/flipped-aurora/gin-vue-admin)

### 1.3 Rights and Responsibilities

Kumo respects the intellectual property rights of Gin-Vue-Admin and all third-party software used by this project.

Kumo claims rights only to the original content and modifications developed by Kumo, to the extent permitted by applicable laws and agreements. Nothing in this notice is intended to transfer or diminish the rights of the original authors or other rights holders.

Any individual or organization that obtains, copies, distributes, or uses this project without authorization shall be responsible for its own actions and any resulting legal consequences.

Kumo shall not be responsible for third-party infringement or other unauthorized activities carried out independently by such individuals or organizations, except where Kumo is legally required to bear responsibility.

No individual or organization may misrepresent themselves as the author, official maintainer, or representative of Gin-Vue-Admin.

## 2. Technical Architecture

Kumo-Admin adopts a frontend-backend separated architecture.

| Component | Technology |
|---|---|
| Backend language | Go |
| Backend framework | Gin |
| ORM | GORM |
| Frontend framework | Vue 3 |
| UI framework | Element Plus |
| Frontend build tool | Vite |
| Database | MySQL / MariaDB |
| Cache | Redis |
| Configuration | Viper |
| Logging | Zap |
| API documentation | Swagger |

The actual dependency versions are determined by `go.mod`, `package.json`, and their corresponding lock files.

## 3. Project Structure

The main project directories are organized as follows:

```text
Kumo-Admin/
├── server/       # Backend source code
├── web/          # Frontend source code
├── assets/       # Project assets
└── README.md
```

The actual directory structure and module responsibilities are determined by the current source code.

## 4. Environment Requirements

| Dependency | Requirement |
|---|---|
| Go | Version specified in `server/go.mod` |
| Node.js | 18.16.0 or later |
| MySQL / MariaDB | Required by the configured database |
| Redis | Required when Redis-dependent features are enabled |
| IDE | GoLand or Visual Studio Code |

Make sure the database and Redis services are available and that the corresponding connection settings are correctly configured before starting the application.

## 5. Development and Running

### 5.1 Backend

Enter the backend directory:

```bash
cd server
```

Download Go dependencies:

```bash
go mod download
```

Run the code generation commands required by the project:

```bash
go generate
```

Start the backend service:

```bash
go run .
```

The backend configuration, database connection, Redis connection, and service port are controlled by the project's configuration files.

### 5.2 Frontend

Enter the frontend directory:

```bash
cd web
```

Install dependencies:

```bash
npm install
```

Start the development server:

```bash
npm run dev
```

Build the frontend:

```bash
npm run build
```

Available scripts can be checked in `web/package.json`.

### 5.3 Local Development

During local development, start the backend and frontend separately.

The frontend communicates with the backend through the API endpoints configured in the frontend project. Make sure the API address and development proxy settings are consistent with the backend configuration.

## 6. API Documentation

Kumo-Admin uses Swagger to generate API documentation.

Install the Swagger generator:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Generate the API documentation from the backend directory:

```bash
cd server
swag init
```

After generation, the Swagger documentation files are placed in the backend documentation directory.

Start the backend service and open:

```text
http://localhost:8888/swagger/index.html
```

The actual service port and documentation route are determined by the current backend configuration.

## 7. Functional Modules

The project provides or integrates the following administration capabilities, subject to the current implementation:

- **User Management**: Manage system users and their assigned roles.
- **Role Management**: Define roles and manage their permissions.
- **Menu Management**: Configure menus and control menu visibility by role.
- **Permission Management**: Manage access permissions for system resources and APIs.
- **API Management**: Maintain API definitions and access control.
- **System Configuration**: Manage application configuration.
- **File Management**: Support file upload and related storage operations.
- **Logging**: Record application and operation logs.
- **Code Generation**: Generate basic code structures for development.

The actual availability and behavior of each module are determined by the current source code.

## 8. Internal Development Guidelines

- Kumo-Admin is maintained as an independent internal project. Development decisions are based on Kumo's requirements and do not aim to preserve compatibility with the upstream Gin-Vue-Admin project.
- Changes to backend APIs should be reviewed together with their frontend dependencies.
- Database schema changes should take migration and existing data into consideration.
- New third-party dependencies must be reviewed for licensing, maintenance status, and security implications.
- Any external sharing, publication, or distribution of this project requires prior internal authorization and review.
- Original notices and applicable third-party license requirements must be retained in accordance with their respective licenses.
