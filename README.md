# Hera Product Configurator Server

The Go API behind the [HERA Bathroom 3D configurator](https://github.com/Eesha-Shahid/hera-product-configurator) and its sales console.

When a shopper saves a vanity design, this server stores it, creates or updates the lead, and follows up straight away. The shopper gets their design link by email and WhatsApp, the showroom gets the new lead by email, and the contact is synced to **Respond.io**, where the AI agent and sales team carry on the WhatsApp conversation. The sales console then reads the leads, pipeline stats and exports from the same API.

![Go](https://img.shields.io/badge/Go-1.23-027774?style=flat-square&logo=go&logoColor=white)
![chi](https://img.shields.io/badge/chi-router-027774?style=flat-square)
![GORM](https://img.shields.io/badge/GORM-Postgres-027774?style=flat-square&logo=postgresql&logoColor=white)
![Respond.io](https://img.shields.io/badge/Respond.io-WhatsApp-25D366?style=flat-square&logo=whatsapp&logoColor=white)
![Resend](https://img.shields.io/badge/Resend-email-027774?style=flat-square)
![Docker](https://img.shields.io/badge/Docker-Cloud_Run-027774?style=flat-square&logo=docker&logoColor=white)

<img src="docs/assets/architecture.svg" alt="Architecture: configurator and sales console on Netlify, this Go API, Postgres, Respond.io and Resend" width="100%" />

---

## Contents

- [What happens when a design is saved](#what-happens-when-a-design-is-saved)
- [Lead pipeline](#lead-pipeline)
- [API](#api)
- [Data model](#data-model)
- [Getting started](#getting-started)
- [Configuration](#configuration)
- [Project structure](#project-structure)
- [Testing and deployment](#testing-and-deployment)

## What happens when a design is saved

<img src="docs/assets/lead-lifecycle.svg" alt="Lead lifecycle from saved design to won" width="100%" />

`POST /v1/configuration-session/create` (`internal/modules/configuration_session`):

1. **Validate** the shopper's name, email and phone. The phone must be in E.164 format, e.g. `+6591234567`.
2. **Upsert the lead.** An existing contact with the same email and phone is reused; otherwise a new one is created.
3. **Sync to Respond.io.** Look the contact up by phone, or create it with first and last name, email and phone. If the contact already carries the **`Appointment`** tag, the shopper has booked a visit, so the booking link is skipped.
4. **Store the design** as a configuration session: the full config as JSONB, metadata such as fees, and a random session key. The shareable link is `CONFIGURATOR_URL?session_key=…`.
5. **Follow up, in parallel** (`errgroup`):

   | Channel | To | What |
   | --- | --- | --- |
   | Email (Resend) | Shopper | *"Your design has been successfully saved"*, sent from the client's support address, with the design link |
   | Email (Resend) | Showroom | *"Potential Client Saved a Design"*: contact details, design link, and whether installation was included |
   | WhatsApp (Respond.io) | Shopper | `saved_configuration` template with their name and design link |
   | WhatsApp (Respond.io) | Shopper | `showroom_appointment` template: showroom address, opening hours and booking link, unless already tagged `Appointment` |

Delivery problems are logged and never fail the save, including a Respond.io outage while creating the contact. Replies arrive in the Respond.io inbox, where the AI agent and the team pick up the conversation.

## Lead pipeline

Every contact returned by the API includes a derived **`stage`** and a **`follow_up_due`** flag (`internal/pkg/contact/pipeline.go`). The same rules are applied in SQL for filtering and stats, so lists, counts and exports always agree.

| Stage | Rule |
| --- | --- |
| `won` | `purchased` is true |
| `visited` | `visited_showroom` is true |
| `appointment` | `next_showroom_appointment_date` is set |
| `contacted` | `followed_up_date_1` is set |
| `new` | none of the above |

**Follow-up due:** not purchased, fewer than three follow-ups, and either no follow-up within **2 days** of the lead being created, or the latest follow-up more than **7 days** ago.

## API

All routes are under `/v1`. Contacts and users need `Authorization: Bearer <JWT>`. **Salespeople only ever see the leads assigned to them**; this is enforced in the module layer, not the client.

### Auth and users

| Method | Route | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/auth/register` | public | Create an account (`admin` or `salesperson`). Salespeople start unapproved. |
| `POST` | `/auth/login` | public | Returns a JWT and the user |
| `POST` | `/auth/forgot-password` | public | Emails a password-reset link (Resend) |
| `POST` | `/auth/reset-password` | public | Sets a new password with the reset token |
| `GET` | `/users/` | signed in | List users (paged when `page` and `limit` are sent; `search`, `approved`, `deleted`) |
| `GET` | `/users/me` | signed in | Current user |
| `POST` | `/users/{id}/approve` | admin | Toggle approval |
| `POST` | `/users/{id}/delete` | admin | Soft-delete or restore |

### Leads (contacts)

| Method | Route | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/contacts/` | admin, salesperson | Paged leads with saved designs, salesperson, `stage` and `follow_up_due` |
| `GET` | `/contacts/stats` | admin, salesperson | Totals per stage, new this week, follow-ups due, upcoming appointments, unassigned, conversion rate |
| `GET` | `/contacts/export` | admin, salesperson | CSV of the filtered leads (max 5,000 rows, safe to open in spreadsheets) |
| `POST` | `/contacts/{id}/update` | admin, salesperson | Update qualification, follow-ups, showroom, purchase and notes. Admins can also reassign. |
| `POST` | `/contacts/bulk-assign` | admin | `{"contact_ids": [1,2], "sales_person_email": "…"}`. An empty email unassigns the leads. |

Query parameters for list, stats and export:

| Param | Values |
| --- | --- |
| `page`, `limit` | paging (list only) |
| `search` | matches name, email or phone (and salesperson email, for admins) |
| `stage` | `new`, `contacted`, `appointment`, `visited`, `won` (ignored by stats, so every stage keeps its count) |
| `buying_phase` | `0` haven't collected keys, `1` collected keys, `2` renovating |
| `visited_showroom`, `purchased` | `true` / `false` |
| `assignment` | `assigned` / `unassigned` |
| `sales_person` | a salesperson's email (admins) |
| `follow_up` | `due` |
| `sort` | `newest` (default), `oldest`, `updated`, `appointment`, `name` |

### Configurator

| Method | Route | Description |
| --- | --- | --- |
| `POST` | `/product-set/get` | Product sets for a client |
| `POST` | `/configuration-session/create` | Save a design with the shopper's contact details (see above) |
| `POST` | `/configuration-session/get` | Load a saved design by session key |
| `POST` | `/configuration-session/update` | Update a saved design's config |

Errors use one JSON shape (`api.Response`) with the right HTTP status: 400, 401, 403, 404 or 500.

## Data model

```mermaid
erDiagram
    clients ||--o{ product_sets : sells
    contacts ||--o{ configuration_sessions : saved
    users |o--o{ contacts : "assigned to"

    contacts {
        serial id PK
        varchar name
        varchar email
        varchar phone
        int customer_buying_phase
        bigint key_collection_date
        text interested_products
        bigint followed_up_date1
        bigint followed_up_date2
        bigint followed_up_date3
        bigint next_showroom_appointment_date
        bool visited_showroom
        bool purchased
        uuid sales_person_id FK
        text notes
        int created_at
        int updated_at
    }
    configuration_sessions {
        serial id PK
        varchar session_key UK
        int version
        jsonb config
        jsonb metadata
        int contact_id FK
    }
    users {
        uuid id PK
        varchar email UK
        text password "bcrypt"
        varchar role "admin, salesperson"
        bool approved
        bigint deleted_at
    }
    clients {
        serial id PK
        varchar name
        varchar contact_email
        varchar support_email
    }
    product_sets {
        serial id PK
        varchar product_set_key
        varchar name
        text logo
        int client_id
    }
```

Dates are Unix seconds. `(email, phone)` is unique on contacts. The schema is in `lib/migration/migration.sql`.

## Getting started

```bash
git clone https://github.com/Eesha-Shahid/hera-product-configurator-server.git
cd hera-product-configurator-server
cp .env.example .env          # fill in the values below
docker compose up --build     # API on :8080 with live reload (air) + Postgres 17
```

Create the tables once:

```bash
psql "postgres://user:password@localhost:5432/hera_product_configurator_db" -f lib/migration/migration.sql
```

Without Docker: `make install && make build && ./bin/main` with a reachable `DATABASE_URL`.

## Configuration

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | Postgres connection string |
| `JWT_SECRET` | Signs login and reset tokens |
| `JWT_EXPIRY` | Login token lifetime in minutes (default 60) |
| `CONFIGURATOR_URL` | Base URL of the configurator; used for design links and CORS |
| `RESPOND_API_URL`, `RESPOND_API_KEY` | Respond.io API (the WhatsApp Business channel is looked up automatically) |
| `RESEND_API_KEY` | Resend API key for all email |

CORS also allows `http://localhost:5173` and Netlify preview deploys (`https://*hera-product-configurator.netlify.app`).

## Project structure

```text
cmd/main.go                  # router, middleware, routes, graceful shutdown
api/definition.go            # request/response types and error renderers
handler/server/              # HTTP handlers (+ contact CSV export)
internal/
├── modules/                 # business logic
│   ├── configuration_session/   # save design → lead → emails + WhatsApp
│   ├── contact/                 # lead list, stats, export, bulk assign, role scoping
│   ├── auth/                    # register, login, approval, password reset
│   └── product_set/
├── pkg/                     # data access and integrations
│   ├── contact/             # GORM accessor, filters, pipeline rules (+ tests)
│   ├── respond_io/          # contacts, tags, WhatsApp templates
│   ├── resend/              # email manager + HTML templates
│   └── configuration_session/ user/ client/ product_set/
├── middleware/              # JWT auth, role checks
└── registry/                # wires accessors, managers, modules and handlers
lib/                         # config, JWT, validation, HTTP client, migration SQL
```

## Testing and deployment

```bash
make test        # go test -v ./...
```

The tests cover the pipeline rules (stage, follow-up due, sort whitelist), the CSV export (including spreadsheet-formula escaping), session links and session-key generation. GitHub Actions runs `make install`, `make build` and `make test` on every push and pull request to `main`.

Production uses `Dockerfile.prod`: a multi-stage build into a small Alpine image that ships the binary and the Resend email templates, deployed to Google Cloud Run (`asia-southeast1`).

---

<sub>Built by [Eesha Shahid](https://github.com/Eesha-Shahid) at [ShopXR](https://shopxr.org) for HERA Bathroom.</sub>
