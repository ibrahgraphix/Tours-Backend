# TourConnect — Full-Stack Tour Booking & Management Platform

TourConnect is a full-stack tour booking and management platform designed to help tour operators manage tours, customer reservations, and payment records through a centralized digital system.

The platform provides a customer-facing interface for discovering tours and submitting bookings, alongside an administration portal for managing tours, bookings, payments, schedules, and company users.

The system is built with React on the frontend and Go (Gin) on the backend, supported by PostgreSQL for persistent data storage.

**Live Demo:** https://tourconnect-sepia.vercel.app/

**Source Code:**
- Frontend: https://github.com/ibrahgraphix/Tours-Frontend
- Backend: https://github.com/ibrahgraphix/Tours-Backend

---

## 1. Overview

TourConnect is designed around a multi-company tour management model.

Each tour company can manage its own tours, customer bookings, and payment records. Customers can browse tours and submit reservations, while company administrators manage day-to-day operations.

The platform has three main user roles:

- **Customer:** Browses tours and submits and manages bookings.
- **Administrator:** Manages company tours, bookings, payment records, and dashboard information.
- **Super Administrator:** Oversees platform users and their roles and company assignments.

The application separates frontend presentation from backend business logic and data access.

## 2. Core Features

### Customer Features

- Customer registration and login.
- Browse available tours.
- View tour descriptions, dates, prices, and images.
- Submit tour bookings.
- View personal booking records.
- Cancel bookings.
- Access customer-facing information and contact pages.

### Company Administration

- Administrative dashboard with operational statistics.
- View and manage company tours.
- Create tours with descriptions, prices, dates, and images.
- Upload and retrieve tour images using Supabase Storage.
- View customer bookings.
- Update booking status and participant numbers.
- Delete bookings.
- Export booking records to Excel.
- Calendar-based tour and schedule management.
- View and manage payment records.
- Record payment methods and amounts.
- Verify payment records.
- Export payment records to Excel.
- Export tour records to Excel.

### Super Administration

- View registered platform users.
- Update user roles.
- Assign users to companies.
- Delete users.
- Manage platform-level user access.

### Platform Capabilities

- JWT-based authentication.
- Access-token and refresh-token lifecycle.
- Role-based backend authorization.
- Company-scoped data access.
- Centralized REST API communication.
- Persistent PostgreSQL storage.
- Cross-origin request configuration.
- Spreadsheet export functionality.

## 3. Technology Stack

| Layer | Technologies |
|---|---|
| Frontend Framework | React 19 |
| Frontend Language | JavaScript (ES Modules) |
| Frontend Build Tool | Vite 7 |
| Routing | React Router DOM 7 |
| HTTP Client | Axios |
| Backend Language | Go 1.24.4 |
| Backend Framework | Gin |
| API Architecture | REST |
| Database | PostgreSQL |
| Database Driver | lib/pq |
| Authentication | JWT |
| Password Security | bcrypt |
| Validation | Go Playground Validator |
| Image Storage | Supabase Storage |
| Email Service | SendGrid / SMTP support |
| Data Export | Excelize, XLSX |
| Frontend Charts | Chart.js |
| Calendar | React Big Calendar |
| Date Utilities | date-fns |
| Frontend Styling | CSS Modules |
| Frontend Deployment | Vercel |
| Backend Hosting | Leapcell |

## 4. System Architecture

TourConnect follows a decoupled client-server architecture.

The React frontend handles user interactions, rendering, routing, and API requests. The Go backend exposes REST endpoints, processes application logic, enforces access controls, and communicates with PostgreSQL and external storage services.

### High-Level Architecture

```mermaid
flowchart TD
    U[Customers / Administrators] --> FE[React 19 Frontend]
    FE --> ROUTER[React Router]
    ROUTER --> CP[Customer Portal]
    ROUTER --> AP[Administration Portal]
    CP --> AX[Axios API Client]
    AP --> AX

    AX --> API[Go Backend - Gin REST API]

    API --> MW[Authentication & Authorization Middleware]
    MW --> H[HTTP Handlers]
    H --> S[Service Layer]
    S --> R[Repository Layer]

    R --> DB[(PostgreSQL)]
    S --> ST[Supabase Storage]
    S --> EM[SendGrid / SMTP]
```

### Backend Request Flow

The backend uses a layered architecture to separate HTTP concerns from business logic and persistence.

```mermaid
flowchart TD
    A[HTTP Request] --> B[Gin Router]
    B --> C[Middleware]
    C --> D[Handler]
    D --> E[Service Layer]
    E --> F[Repository Layer]
    F --> G[(PostgreSQL)]
    G --> F
    F --> E
    E --> D
    D --> H[HTTP Response]
```

### Architectural Responsibilities

- **Frontend:** User interface, navigation, forms, dashboards, and API integration.
- **Router and Middleware:** Request routing, authentication, and role checks.
- **Handlers:** HTTP request parsing, validation, and response generation.
- **Services:** Application operations and business rules.
- **Repositories:** Database queries and persistence.
- **PostgreSQL:** Persistent application records.
- **Supabase Storage:** Tour image storage and public image URL resolution.

## 5. Authentication & Authorization

TourConnect implements JWT-based authentication with separate access and refresh tokens.

### Authentication Workflow

1. A user submits login credentials.
2. The backend validates the credentials.
3. The backend generates an access token containing user identity, role, company ID, and super-administrator status.
4. A refresh token is generated and stored server-side.
5. The refresh token is returned through an HTTP-only cookie.
6. The frontend uses the access token in authenticated API requests.
7. When the access token expires, the frontend can request a refresh.
8. The backend validates the refresh token, checks its stored value, and rotates it.
9. Logout clears the stored refresh token and cookie.

### Authorization

The backend uses dedicated middleware for authentication and role-based access.

| Middleware | Responsibility |
|---|---|
| AuthMiddleware | Validates the access token and loads user context |
| RequireRoles | Restricts endpoints to specified user roles |
| SuperAdminOnly | Restricts platform-level operations to super administrators |

### Company-Level Access Control

The backend associates administrators with a company ID and uses that context when retrieving or modifying company resources.

This supports separation of operational data between different tour companies.

Super-administrator operations are handled through a separate route group.

**Security note:** The backend also retains a legacy `X-User-Email` authentication fallback. Production deployments should prefer bearer-token authentication and review whether the legacy fallback should be disabled.

Email verification endpoints currently return compatibility success responses without performing actual verification. Email verification should therefore not be considered an active account-security control.

## 6. Database Architecture

TourConnect uses PostgreSQL for persistent data storage.

The backend accesses the database through Go's `database/sql` package and the PostgreSQL `lib/pq` driver.

The repository layer encapsulates database operations, while service and handler layers use those repositories to implement application functionality.

### Main Data Models

| Model | Responsibility |
|---|---|
| User | Account identity, role, company assignment, and authentication data |
| Company | Company information and administrative ownership |
| Tour | Tour details, schedule, pricing, image reference, and company association |
| Booking | Customer reservation information, participant count, status, and company association |
| Payment | Booking reference, amount, method, status, verification state, and date |
| Dashboard | Aggregated operational statistics |

### Data Relationships

The application uses company identifiers to associate tours and bookings with the relevant company.

Bookings reference tours, and payment records reference bookings.

```mermaid
erDiagram
    COMPANY ||--o{ USER : assigns
    COMPANY ||--o{ TOUR : owns
    COMPANY ||--o{ BOOKING : manages
    TOUR ||--o{ BOOKING : receives
    BOOKING ||--o{ PAYMENT : records

    COMPANY {
        int id
    }

    USER {
        int id
        string email
        string role
        int company_id
        boolean is_superadmin
    }

    TOUR {
        int id
        string name
        string description
        datetime date
        float price
        string image_url
        int company_id
    }

    BOOKING {
        int id
        int tour_id
        string full_name
        string email
        int number_of_people
        string status
        int company_id
    }

    PAYMENT {
        int id
        int booking_id
        float amount
        string method
        string status
        boolean verified
    }
```

The diagram represents the application's logical model and associations. The repository does not include database migration or schema-definition files, so exact SQL constraints and physical table definitions are not specified here.

### Database Connection

The backend supports PostgreSQL connection configuration through:

- `DATABASE_URL`
- Individual connection variables: `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_SSLMODE`.

Connection pooling parameters can also be configured.

## 7. REST API Architecture

The backend exposes REST endpoints through Gin.

Routes are organized around authentication, tours, bookings, administration, payments, and super-administrator operations.

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/signup` | Register a user |
| POST | `/api/login` | Authenticate a user |
| POST | `/refresh` | Refresh access token |
| POST | `/logout` | End the refresh-token session |
| GET | `/verify` | Compatibility verification endpoint |
| POST | `/verify-code` | Compatibility verification endpoint |

### Companies and Tours

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/companies` | List companies |
| GET | `/api/tours` | Retrieve tours available to the authenticated user |
| POST | `/api/tours` | Create a tour |
| GET | `/api/admin/my-tours` | Retrieve company tours |
| POST | `/api/admin/my-tours` | Create a company tour |
| DELETE | `/api/admin/my-tours/:id` | Delete a company tour |
| GET | `/api/admin/my-tours/export` | Export company tours |

### Bookings

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/bookings` | Create a booking |
| GET | `/api/bookings/:email` | Retrieve bookings by customer email |
| PATCH | `/api/bookings/:id/cancel` | Cancel a booking |
| GET | `/api/admin/bookings` | Retrieve company bookings |
| PATCH | `/api/admin/bookings/:id` | Update booking information |
| PUT | `/api/admin/bookings/:id/status` | Update booking status |
| DELETE | `/api/admin/bookings/:id` | Delete a booking |
| GET | `/api/admin/bookings/export` | Export bookings |

### Payments

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/payments` | Retrieve company payment records |
| POST | `/api/payments` | Create or update a payment record |
| PUT | `/api/payments/:id/update` | Update payment details |
| PUT | `/api/payments/:id/verify` | Verify a payment record |
| DELETE | `/api/payments/:id` | Delete a payment record |
| GET | `/api/payments/export` | Export payment records |

### Dashboard and Super Administration

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/admin/dashboard` | Retrieve dashboard statistics |
| GET | `/api/superadmin/users` | List platform users |
| PUT | `/api/superadmin/users/:id/role` | Update user role and company |
| DELETE | `/api/superadmin/users/:id` | Delete a platform user |

Protected endpoints use authentication and role middleware as configured in the backend router.

The payment endpoints manage administrative payment records and verification. The inspected implementation does not establish an integrated online payment gateway.

## 8. Project Structure

### Frontend Repository

```text
Tours-Frontend/
│
├── public/
├── src/
│   ├── api/
│   ├── assets/
│   ├── components/
│   ├── layouts/
│   ├── pages/
│   │   ├── UserEntry/
│   │   ├── admin/
│   │   └── customer/
│   ├── constants/
│   ├── router.jsx
│   ├── App.jsx
│   └── main.jsx
│
├── env.development
├── env.production
├── package.json
├── vite.config.js
└── vercel.json
```

### Backend Repository

```text
Tours-Backend/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── constants/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── service/
│   └── util/
│
├── go.mod
├── go.sum
└── .gitignore
```

### Backend Package Responsibilities

- `cmd/server`: Application entry point, dependency initialization, middleware configuration, and route registration.
- `internal/handler`: HTTP handlers for authentication, tours, bookings, payments, dashboards, and users.
- `internal/middleware`: Authentication, role checks, and super-administrator authorization.
- `internal/model`: Request, response, and application data structures.
- `internal/repository`: PostgreSQL queries and data persistence.
- `internal/service`: Application operations and business logic.
- `internal/util`: JWT helpers, password hashing, email utilities, storage integration, and shared context helpers.
- `internal/constants`: Shared application messages and response codes.

## 9. Deployment Architecture

The application is deployed as separate frontend and backend services.

| Component | Platform / Service |
|---|---|
| React Frontend | Vercel |
| Go REST API | Leapcell |
| Relational Database | PostgreSQL |
| Tour Image Storage | Supabase Storage |
| Email Delivery Support | SendGrid / SMTP |

### Deployment Flow

```mermaid
flowchart TD
    U[Browser] --> V[Vercel Frontend]
    V --> L[Leapcell Go API]
    L --> P[(PostgreSQL)]
    L --> S[Supabase Storage]
    L --> E[SendGrid / SMTP]
```

The backend configures CORS to allow the configured client origin and the TourConnect Vercel deployment.

### Configuration

The frontend uses:

```env
VITE_API_URL
VITE_CLIENT_URL
```

The backend reads its configuration from environment variables, including database connection details, JWT secrets, storage credentials, email service credentials, and server port.

Sensitive credentials should be configured through deployment environment settings rather than committed to source control.

## 10. Local Development Setup

TourConnect consists of two separate repositories. Both applications must be configured to communicate with each other.

### Prerequisites

- Node.js and npm
- Go 1.24.4 or compatible version
- PostgreSQL database
- Git
- Supabase project and storage bucket for image uploads

### A. Backend Setup

**1. Clone the backend**

```bash
git clone https://github.com/ibrahgraphix/Tours-Backend.git
cd Tours-Backend
```

**2. Configure environment variables**

Create a `.env` file in the backend project directory.

Example configuration:

```env
PORT=3000
CLIENT_URL=http://localhost:5173

DATABASE_URL

JWT_SECRET
REFRESH_SECRET

ACCESS_TOKEN_MINUTES=30
REFRESH_TOKEN_DAYS=7

SUPABASE_URL
SUPABASE_SERVICE_ROLE_KEY
SUPABASE_BUCKET_NAME

SENDGRID_API_KEY
SENDGRID_FROM_EMAIL

APP_ENV=development
APP_URL=http://localhost:5173
```

Alternatively, configure the individual PostgreSQL variables:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER
DB_PASSWORD
DB_NAME
DB_SSLMODE
```

Use strong, unique JWT secrets in production. Never commit actual credentials or service-role keys.

**3. Install dependencies**

```bash
go mod download
```

**4. Start the backend**

```bash
go run ./cmd/server
```

The server defaults to port `3000` when `PORT` is not configured.

### B. Frontend Setup

**1. Clone the frontend**

```bash
git clone https://github.com/ibrahgraphix/Tours-Frontend.git
cd Tours-Frontend
```

**2. Install dependencies**

```bash
npm install
```

**3. Configure the frontend**

Create a `.env` file:

```env
VITE_API_URL=http://localhost:3000
VITE_CLIENT_URL=http://localhost:5173
```

**4. Start the development server**

```bash
npm run dev
```

**5. Build for production**

```bash
npm run build
```

**6. Preview the production build**

```bash
npm run preview
```

### Frontend Scripts

| Command | Description |
|---|---|
| `npm run dev` | Start Vite development server |
| `npm run build` | Build frontend for production |
| `npm run preview` | Preview production build |
| `npm run lint` | Run ESLint checks |

### Database Preparation

The backend connects to an existing PostgreSQL database. Database schema creation and migration scripts are not included in the inspected repository, so the required database structure must be provisioned separately.

## 11. Engineering Considerations

TourConnect demonstrates several full-stack engineering practices:

- **Separation of Concerns:** Frontend, handlers, services, repositories, and data models have distinct responsibilities.
- **Layered Backend Architecture:** HTTP handling is separated from application logic and database operations.
- **REST API Design:** Application capabilities are exposed through resource-oriented HTTP endpoints.
- **Authentication Lifecycle:** Access and refresh tokens are managed separately, with refresh-token rotation and server-side persistence.
- **Role-Based Authorization:** Middleware protects administrative and super-administrative operations.
- **Multi-Company Data Isolation:** Company identifiers are used to scope administrative data and operations.
- **Database Connection Management:** PostgreSQL connections use configurable pooling and connection health checks.
- **External Storage Integration:** Supabase Storage handles tour image uploads and public image URL resolution.
- **Operational Reporting:** Administrative records can be exported to Excel.
- **Cross-Origin Configuration:** The backend explicitly configures allowed frontend origins and request headers.
- **Configuration Management:** Runtime configuration is supplied through environment variables.

## 12. Future Improvements

Potential areas for further engineering development include:

- Implement real email verification and account activation.
- Add database migration and schema versioning.
- Introduce automated unit, integration, and API tests.
- Add OpenAPI/Swagger API documentation.
- Strengthen booking ownership checks and cancellation authorization.
- Remove legacy email-header authentication in favor of bearer-token authentication.
- Add stricter validation for uploaded images and request payloads.
- Introduce a dedicated online payment gateway integration.
- Add payment reconciliation and transaction audit history.
- Improve structured logging, monitoring, and error tracking.
- Add pagination and filtering for large administrative datasets.
- Introduce automated deployment and continuous integration workflows.

## 13. Author

**Ibrahim Suphian Shelukindo**

Full-Stack Developer

- GitHub: [@ibrahgraphix](https://github.com/ibrahgraphix)
- LinkedIn: [Ibrahim Shelukindo](https://www.linkedin.com/in/ibrahim-shelukindo-a8a496225/)
