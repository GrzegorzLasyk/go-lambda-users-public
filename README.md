# Go Lambda Users

An educational serverless REST API built with **Go**, **AWS Lambda**, **Amazon API Gateway**, **Amazon RDS for PostgreSQL**, **AWS Secrets Manager**, and **AWS CloudFormation**. A separate **Terraform** implementation is included for local, educational validation (not deployed to AWS).

The project follows **Hexagonal Architecture (Ports and Adapters)**. Application logic depends on ports and domain types, not on AWS, PostgreSQL, or delivery-specific implementations.

## Current status

The application exposes a public HTTP endpoint:

```http
GET /users
```

**The API retrieves users from PostgreSQL running on Amazon RDS.**

The endpoint was successfully tested on 9 November 2026 and returned three users stored in the database:

```json
[
  {
    "id": 1,
    "name": "John",
    "email": "john@example.com"
  },
  {
    "id": 2,
    "name": "Alice",
    "email": "alice@example.com"
  },
  {
    "id": 3,
    "name": "Bob",
    "email": "bob@example.com"
  }
]
```

The original mock repository remains in the project as an alternative adapter, but the deployed API uses PostgreSQL.

Implemented components:

- Amazon API Gateway HTTP API.
- `go-get-users` Lambda with PostgreSQL integration.
- Hexagonal Architecture with inbound and outbound ports.
- PostgreSQL repository implemented using `pgxpool`.
- Private VPC networking and security groups.
- Amazon RDS for PostgreSQL.
- AWS Secrets Manager for database credentials.
- TLS-encrypted PostgreSQL connections with certificate verification.
- `go-users-db-admin` Lambda for database initialization.
- CloudFormation Custom Resource for role bootstrap and migrations.
- Versioned SQL migrations and initial seed data.
- Three independent CloudFormation stacks.
- Terraform modules for network, database, DB administration and API (validated locally, not applied).
- Separate Terraform DB Admin Lambda entry point and controlled migration invocation.
- GitHub Actions validation of Go, CloudFormation and Terraform.

The database initialization Custom Resource successfully completed on 7 November 2026. The PostgreSQL-backed API was successfully invoked on 9 November 2026.

## Architecture

### 1. Application Request Flow

The following diagram shows how an HTTP request is processed by the application.

```mermaid
flowchart TD
    Client["HTTP Client"]
    Gateway["Amazon API Gateway"]
    Lambda["AWS Lambda: go-get-users"]
    InPort["Inbound Port: ListUsers"]
    UseCase["Application: ListUsersUseCase"]
    OutPort["Outbound Port: UserRepository"]
    Repository["PostgreSQL Repository Adapter"]
    Pool["pgxpool"]
    RDS[("Amazon RDS PostgreSQL")]

    Client -->|"GET /users"| Gateway
    Gateway --> Lambda
    Lambda --> InPort
    InPort --> UseCase
    UseCase --> OutPort
    OutPort --> Repository
    Repository --> Pool
    Pool -->|"TLS / SQL SELECT"| RDS
```

**Request processing:**

1. The HTTP client sends a `GET /users` request.
2. API Gateway invokes the `go-get-users` Lambda function.
3. The Lambda inbound adapter invokes the application through the `ListUsers` inbound port.
4. `ListUsersUseCase` calls the `UserRepository` outbound port.
5. The PostgreSQL repository adapter executes a query using `pgxpool`.
6. PostgreSQL returns the user records.
7. The repository maps database rows to domain entities.
8. The Lambda adapter returns a JSON response through API Gateway.

The repository executes:

```sql
SELECT id, name, email
FROM public.users
ORDER BY id;
```

The application use case does not know whether users come from PostgreSQL, a mock repository, or another data source.

### 2. Dependency Flow

The following diagram illustrates code dependencies between components of the Hexagonal Architecture.

```mermaid
flowchart TB
    subgraph Infrastructure["Infrastructure / Adapters"]
        Lambda["AWS Lambda Inbound Adapter"]
        Postgres["PostgreSQL Outbound Adapter"]
        Mock["Mock Repository Adapter"]
    end

    subgraph Core["Application Core"]
        InPort["Inbound Port: ListUsers"]
        UseCase["Application: ListUsersUseCase"]
        OutPort["Outbound Port: UserRepository"]
        Domain["Domain: User"]
    end

    Lambda -->|"depends on"| InPort
    UseCase -.->|"implements"| InPort
    UseCase -->|"depends on"| OutPort

    Postgres -.->|"implements"| OutPort
    Mock -.->|"implements"| OutPort

    InPort --> Domain
    OutPort --> Domain
    UseCase --> Domain

    classDef adapter fill:#0f766e,color:#fff,stroke:#115e59
    classDef port fill:#1d4ed8,color:#fff,stroke:#1e40af
    classDef application fill:#4338ca,color:#fff,stroke:#3730a3
    classDef domain fill:#b45309,color:#fff,stroke:#92400e

    class Lambda,Postgres,Mock adapter
    class InPort,OutPort port
    class UseCase application
    class Domain domain
```

**Dependency rules:**

1. The domain layer has no dependencies on application or infrastructure code.
2. The application layer contains use cases and business logic.
3. Inbound ports define operations exposed by the application.
4. Outbound ports define interfaces required by application use cases.
5. Inbound adapters invoke application operations through inbound ports.
6. Outbound adapters implement interfaces defined by outbound ports.
7. Application logic never imports AWS SDK or PostgreSQL driver implementations.
8. Composition roots connect concrete implementations to application ports.

In Go, interface implementation is implicit.

The `UserRepository` interface can be implemented by multiple adapters without changing `ListUsersUseCase`.

### 3. Database Connection Initialization

The `go-get-users` Lambda initializes its dependencies at the application entrypoint.

```mermaid
flowchart TD
    Main["cmd/lambda/main.go"]
    AWS["AWS SDK Configuration"]
    Secrets["Secrets Manager Adapter"]
    Credentials["Application Credentials: users_app"]
    CA["Embedded RDS CA Bundle"]
    Factory["PostgreSQL Pool Factory"]
    Pool["pgxpool.Pool"]
    Ping["PostgreSQL Connectivity Check"]
    Repository["PostgreSQL UserRepository"]
    UseCase["ListUsersUseCase"]
    Handler["Lambda Handler"]

    Main --> AWS
    AWS --> Secrets
    Secrets --> Credentials
    Credentials --> Factory
    CA --> Factory
    Factory --> Pool
    Pool --> Ping
    Ping --> Repository
    Repository --> UseCase
    UseCase --> Handler
```

The initialization process:

1. Reads database host, port, name, and secret ARN from environment variables.
2. Loads the AWS SDK configuration.
3. Retrieves the application database credentials from AWS Secrets Manager.
4. Loads the embedded Amazon RDS CA certificate bundle.
5. Creates a PostgreSQL connection pool using `pgxpool`.
6. Verifies connectivity with `pool.Ping()`.
7. Creates the PostgreSQL repository adapter.
8. Injects the repository into `ListUsersUseCase`.
9. Starts the Lambda handler.

The database password is not stored in Lambda environment variables.

The connection pool is created once per Lambda execution environment and can be reused across invocations.

**Connection pool configuration:**

| Setting | Value |
|---|---|
| Driver | `pgx/v5` |
| Pool | `pgxpool` |
| Maximum connections | 2 per Lambda execution environment |
| Minimum connections | 0 |
| Maximum connection lifetime | 30 minutes |
| Maximum idle time | 5 minutes |
| TLS | TLS 1.2 or newer |
| Certificate validation | CA and hostname verification |
| Connection timeout | 5 seconds |

The pool size is intentionally small because the project uses a small RDS instance.

Each Lambda execution environment maintains its own pool. The configured limit is not a global limit across all concurrent Lambda environments.

### 4. Database Initialization Flow

Database administration is handled by a separate Lambda function.

```mermaid
flowchart TD
    CF["CloudFormation: DatabaseInitialization"]
    Admin["go-users-db-admin Lambda"]
    Handler["CloudFormation Inbound Adapter"]
    UC["InitializeDatabase Use Case"]
    Secrets["Secrets Manager Credentials Adapter"]
    Roles["PostgreSQL Role Bootstrap Adapter"]
    Migrations["SQL Migration Runner"]
    RDS[("RDS PostgreSQL")]
    Response["Presigned S3 Response URL"]

    CF -->|"Create / Update / Delete"| Admin
    Admin --> Handler
    Handler --> UC

    UC --> Secrets
    UC --> Roles
    UC --> Migrations

    Roles --> RDS
    Migrations --> RDS

    Handler -->|"HTTP PUT: SUCCESS / FAILED"| Response
    Response -.-> CF
```

On `Create` and `Update`, the admin Lambda:

1. Retrieves administrator and application credentials.
2. Creates or updates the `users_app` PostgreSQL role.
3. Grants required permissions.
4. Applies pending SQL migrations.
5. Sends a response to CloudFormation.

The initialization process is designed to support repeated execution.

On `Delete`, the Custom Resource acknowledges the request without explicitly dropping database tables, roles, or schemas.

CloudFormation requires a response at the Custom Resource's presigned S3 URL. Returning successfully from Lambda alone does not complete the operation.

The handler uses sanitized diagnostics to avoid exposing database credentials and sensitive SQL.

## Project Structure

```text
go-lambda-users/
├── cmd/
│   ├── lambda/
│   │   └── main.go
│   └── db-admin/
│       └── main.go
├── internal/
│   ├── domain/
│   │   └── user.go
│   ├── application/
│   │   └── list_users.go
│   ├── ports/
│   │   ├── inbound/
│   │   │   └── list_users.go
│   │   └── outbound/
│   │       └── user_repository.go
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── lambda/
│   │   │       └── handler.go
│   │   └── outbound/
│   │       ├── mock/
│   │       │   └── user_repository.go
│   │       ├── postgres/
│   │       │   ├── user_repository.go
│   │       │   └── pool.go
│   │       └── secretsmanager/
│   │           └── credentials.go
│   └── dbadmin/
│       ├── application/
│       │   └── initialize_database.go
│       ├── ports/
│       │   ├── inbound/
│       │   └── outbound/
│       ├── adapters/
│       │   ├── inbound/
│       │   │   └── cloudformation/
│       │   │       └── handler.go
│       │   └── outbound/
│       │       ├── secretsmanager/
│       │       ├── postgres/
│       │       └── migrations/
│       └── certs/
│           ├── embed.go
│           └── rds-ca-bundle.pem
├── migrations/
│   ├── schema/
│   │   ├── embed.go
│   │   ├── 00001_create_users.sql
│   │   └── 00002_seed_users.sql
│   └── bootstrap/
├── infrastructure/
│   └── cloudformation/
│       ├── network.yaml
│       ├── database.yaml
│       └── lambda.yaml
├── build/
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

The `build/` directory contains generated artifacts and is excluded from Git.

### Database Migrations

SQL migrations are embedded into the database administration Lambda binary using Go's `embed` package.

The project currently includes:

- `00001_create_users.sql` — creates the `public.users` table.
- `00002_seed_users.sql` — inserts initial example users.

The migration runner:

- Tracks applied migration versions and checksums in `public.schema_migrations`.
- Executes pending migrations.
- Uses transactions and a PostgreSQL advisory lock.
- Detects unexpected changes to previously applied migrations.
- Grants the application role the permissions required to read user data.

The API Lambda only reads user data. It does not execute database migrations.

## AWS Infrastructure

Infrastructure is managed using **AWS CloudFormation**.

Three separate stacks are used:

| Stack | CloudFormation Template | Purpose |
|---|---|---|
| `go-users-network` | `network.yaml` | VPC, private subnets, security groups, VPC endpoints |
| `go-users-database` | `database.yaml` | RDS, Secrets Manager, database administration Lambda, Custom Resource |
| `go-users-lambda` | `lambda.yaml` | API Gateway, application Lambda, IAM and CloudWatch |

### AWS Architecture

```mermaid
flowchart TD
    Client["HTTP Client"]
    Gateway["Amazon API Gateway HTTP API"]
    Lambda["AWS Lambda: go-get-users"]
    Secrets["AWS Secrets Manager"]
    RDS[("Amazon RDS PostgreSQL")]
    Admin["AWS Lambda: go-users-db-admin"]
    CF["AWS CloudFormation"]
    S3[("S3 Deployment Artifacts")]

    Client -->|"GET /users"| Gateway
    Gateway --> Lambda
    Lambda -->|"GetSecretValue"| Secrets
    Lambda -->|"TLS / PostgreSQL"| RDS

    CF -.->|"Manages API infrastructure"| Gateway
    CF -.->|"Manages Lambda functions"| Lambda
    CF -.->|"Triggers initialization"| Admin

    Admin -->|"Bootstrap + Migrations"| RDS
    Admin --> Secrets

    S3 -.->|"Lambda ZIP"| Lambda
    S3 -.->|"Lambda ZIP"| Admin
```

### Networking

The VPC configuration uses:

| Resource | Configuration |
|---|---|
| VPC CIDR | `10.20.0.0/16` |
| Private subnet A | `10.20.1.0/24` |
| Private subnet B | `10.20.2.0/24` |
| Availability Zones | Two |
| Database port | `5432` |
| NAT Gateway | Not configured |
| Secrets Manager access | Interface VPC Endpoint |
| S3 access | Gateway VPC Endpoint |

Both Lambda functions use the existing private networking infrastructure.

The database security group allows PostgreSQL connections from the Lambda security group.

The Secrets Manager VPC Endpoint enables the functions to retrieve credentials without requiring NAT or direct internet connectivity.

The S3 Gateway Endpoint also supports delivery of CloudFormation Custom Resource responses.

### Amazon RDS PostgreSQL

The educational database uses:

| Setting | Value |
|---|---|
| Database identifier | `go-users-postgres` |
| Engine | PostgreSQL |
| Instance class | `db.t4g.micro` |
| Database name | `usersdb` |
| Storage | 20 GiB, gp2 |
| Storage encryption | Enabled |
| Availability | Single-AZ |
| Public access | Disabled |
| Master username | `appadmin` |
| Application username | `users_app` |

The administrator password is managed by RDS through Secrets Manager.

The application user has separate credentials stored in another secret.

The API Lambda uses the application credentials, not the database administrator credentials.

### TLS Security

Both database administration and application connections use TLS.

The project includes an embedded RDS CA bundle for `eu-north-1`.

The PostgreSQL pool is configured to:

- Require encrypted database connections.
- Verify the database server certificate.
- Verify the database hostname.
- Disable insecure connection fallbacks.
- Require TLS 1.2 or newer.

**Database lifecycle warning:** The educational CloudFormation configuration uses `DeletionPolicy: Delete` for RDS and has deletion protection disabled. Deleting or replacing resources can destroy data.

Create an appropriate snapshot before risky database operations.

SQL changes already executed by a Custom Resource are not automatically rolled back when CloudFormation rolls back a stack update.

### API Gateway

The API exposes:

```http
GET /users
```

The route uses an AWS Lambda proxy integration with payload format version `2.0`.

The endpoint is currently public and does not require authentication.

It should only expose non-sensitive development data.

### S3 Deployment Bucket

Lambda deployment packages are uploaded to an existing private S3 bucket:

```text
go-users-artifacts-artifactsbucket-uwftpliq3dni
```

The bucket is not recreated by the current CloudFormation templates.

Deployment packages use SHA-256-based object keys:

```text
lambda/<sha256>.zip
db-admin/<sha256>.zip
```

This allows CloudFormation to detect Lambda code changes when a different artifact key is supplied.

## Prerequisites

Required tools:

- Go (version specified in `go.mod`; currently Go 1.27).
- Terraform >= 1.11 for optional Terraform validation (CI uses 1.17.1).
- GNU Make.
- AWS CLI v2.
- ZIP.
- `shasum`.
- Python 3.
- An AWS account with appropriate permissions.
- An existing private S3 artifact bucket.

Verify AWS authentication:

```bash
aws --profile default --region eu-north-1 sts get-caller-identity
```

Default Make configuration:

| Setting | Value |
|---|---|
| Region | `eu-north-1` |
| AWS CLI profile | `default` |
| Lambda runtime | `provided.al2023` |
| Architecture | `arm64` |
| API Lambda | `go-get-users` |
| DB admin Lambda | `go-users-db-admin` |
| API stack | `go-users-lambda` |
| Database stack | `go-users-database` |
| Network stack | `go-users-network` |

Make variables can be overridden:

```bash
make status REGION=eu-north-1 PROFILE=default
```

For deployments to another region, review regional dependencies, RDS CA certificates, VPC exports and S3 bucket availability.

## Build and Deployment

The Makefile automates:

- Go formatting and static analysis.
- Go tests.
- Building and packaging the separate Terraform DB Admin Lambda.
- Local-only Terraform formatting and validation.
- Lambda binary compilation.
- ZIP packaging.
- CloudFormation validation.
- Uploading artifacts to S3.
- API Lambda deployment.
- Preparation of database Change Sets.
- Stack status inspection.
- Lambda log inspection.

### Local Development

Format Go code:

```bash
make fmt
```

Run static analysis:

```bash
make vet
```

Run Go tests:

```bash
make test
```

Run vet and tests together:

```bash
make check
```

### Build API Lambda

```bash
make build
make package
```

Generated files:

```text
build/bootstrap
build/function.zip
```

### Build Database Administration Lambda

```bash
make build-db-admin
make package-db-admin
```

Generated files:

```text
build/db-admin/bootstrap
build/db-admin/function.zip
```

For the distinct Terraform invocation contract, build and package the third Lambda separately:

```bash
make build-db-admin-terraform
make package-db-admin-terraform
```

This produces `build/db-admin-terraform/function.zip`. The CloudFormation and Terraform DB Admin archives are **not interchangeable**.

All Lambda binaries are compiled for Linux ARM64 using:

```text
GOOS=linux
GOARCH=arm64
CGO_ENABLED=0
```

The `lambda.norpc` build tag is used.

Each Lambda ZIP archive contains a root-level executable named `bootstrap`.

### CloudFormation Validation

Validate all three templates:

```bash
make validate
```

Or validate individual templates:

```bash
make validate-network
make validate-database
make validate-lambda
```

Validation does not guarantee successful deployment.

### Deploy Network Stack

```bash
make deploy-network
```

This creates or updates the network stack.

The network stack must exist before the database stack because the database imports VPC networking resources.

Network updates should be reviewed carefully before deployment.

### Database Deployment — Controlled Change Set

Prepare a database Change Set:

```bash
make plan-database
```

This command:

1. Runs Go checks.
2. Builds the database administration Lambda.
3. Uploads its ZIP package to S3.
4. Validates the database template.
5. Creates a CloudFormation Change Set without executing it.

List available Change Sets:

```bash
make database-change-sets
```

Inspect a specific Change Set:

```bash
aws --profile default --region eu-north-1 \
  cloudformation describe-change-set \
  --stack-name go-users-database \
  --change-set-name CHANGE_SET_NAME \
  --query 'Changes[].ResourceChange.{Action:Action,Resource:LogicalResourceId,Replacement:Replacement}' \
  --output table
```

Replace `CHANGE_SET_NAME` with the actual Change Set name.

After reviewing the changes and confirming that no unexpected RDS replacement is planned, execute the selected Change Set:

```bash
aws --profile default --region eu-north-1 \
  cloudformation execute-change-set \
  --stack-name go-users-database \
  --change-set-name CHANGE_SET_NAME
```

Database Custom Resource operations may modify PostgreSQL roles, permissions and schema.

Do not execute database Change Sets only to test ZIP packaging.

### Deploy API Lambda

Deploy the application Lambda and API Gateway:

```bash
make deploy-lambda
```

Or run checks before deploying:

```bash
make deploy
```

**`make deploy` only deploys the `go-users-lambda` stack.**

It does not modify RDS or run database migrations.

The API Lambda CloudFormation configuration includes:

- IAM permissions to read the application secret.
- VPC subnet and security group configuration.
- PostgreSQL host, port and database name.
- Application secret ARN.
- Lambda timeout and memory configuration.

Database passwords are never passed as CloudFormation parameters or plaintext Lambda environment variables.

### Inspect Stack Status

```bash
make status
```

For individual stacks:

```bash
make status-network
make status-database
make status-lambda
```

Successful CloudFormation statuses include:

```text
CREATE_COMPLETE
UPDATE_COMPLETE
```

## Verify the API

### Get Endpoint URL

```bash
make api-url
```

The URL is retrieved from the CloudFormation output `GetUsersUrl`.

Example format:

```text
https://<api-id>.execute-api.eu-north-1.amazonaws.com/users
```

### Send HTTP Request

```bash
curl -i "$(make -s api-url)"
```

Expected result:

```http
HTTP/2 200
```

With a JSON array of users retrieved from PostgreSQL.

### Invoke Lambda Directly

```bash
make invoke
```

The direct invocation response is saved locally to:

```text
build/response.json
```

The API Gateway request is the primary check for the deployed HTTP endpoint.

## CloudWatch Logs

Application Lambda logs:

```bash
make logs
```

Database administration Lambda logs:

```bash
make db-admin-logs
```

Database stack events:

```bash
make database-events
```

CloudWatch log groups:

```text
/aws/lambda/go-get-users
/aws/lambda/go-users-db-admin
```

Successful application initialization includes:

```text
PostgreSQL connection pool initialized
Users Lambda initialized successfully
```

Successful database initialization includes:

```text
INFO database initialization completed
INFO CloudFormation response delivered: status=SUCCESS
```

If initialization fails:

1. Inspect recent Lambda logs.
2. Inspect CloudFormation stack events.
3. Verify the Lambda configuration and artifact version.
4. Check Secrets Manager, VPC networking, TLS and PostgreSQL connectivity.
5. Avoid repeating failed deployments without identifying the cause.

Do not log plaintext passwords, secret values, database connection strings containing credentials or sensitive SQL statements.

## Terraform — educational alternative (not deployed)

The `infrastructure/terraform/` directory describes a **separate** VPC, RDS instance, Secrets Manager secrets, DB Admin Lambda and optional HTTP API. It does **not** manage or import the CloudFormation-owned resources already deployed.

Read [Terraform guide](infrastructure/terraform/README.md) for the architecture, validation procedure, security boundaries, initialization modes and differences from CloudFormation.

Local validation from the repository root:

```bash
make terraform-check
```

Terraform uses an ephemeral password generator and Secrets Manager's write-only secret value argument; it requires Terraform >= 1.11. Even without storing the application password in State, State must still be protected because it contains infrastructure identifiers and may contain other sensitive metadata. Rotating a database secret is a controlled operation, not a zero-downtime automatic rotation solution.

Terraform's `enable_database_initialization` and `enable_api` switches both default to `false`. A public API is permitted only with an explicit database initialization strategy. **Never run Terraform apply or destroy against the existing CloudFormation deployment.** Running Terraform apply in a separate environment may create billable AWS resources.

## Security and Cost Considerations

- AWS Secrets Manager stores database credentials.
- The API Lambda uses a dedicated PostgreSQL application role.
- Database connections are encrypted using TLS.
- RDS is deployed in private subnets.
- The deployment S3 bucket should remain private.
- AWS credentials and secret values must never be committed to Git.
- RDS, VPC interface endpoints, storage, snapshots and CloudWatch may incur costs.
- The API endpoint is publicly accessible and currently unauthenticated.
- Review CloudFormation Change Sets before infrastructure updates.
- CloudFormation stack deletion is intentionally not automated in the Makefile.
- Database operations are not automatically reversed during CloudFormation rollback.

### Cleanup Local Build Artifacts

```bash
make clean
```

This removes only the local `build/` directory.

It does not delete deployed AWS resources.

## Roadmap

### Stage 1 — AWS Lambda

- [x] Hexagonal Architecture foundation.
- [x] Go Lambda application.
- [x] Mock user repository.
- [x] CloudFormation deployment.
- [x] Direct Lambda invocation using AWS CLI.

### Stage 2 — API Gateway

- [x] HTTP API configuration.
- [x] `GET /users` route.
- [x] API Gateway integration with AWS Lambda.

### Stage 3 — PostgreSQL / RDS

- [x] VPC and private subnet configuration.
- [x] Security Groups and VPC Endpoints.
- [x] PostgreSQL database in Amazon RDS.
- [x] AWS Secrets Manager integration.
- [x] Database administration Lambda.
- [x] PostgreSQL role bootstrap.
- [x] Versioned SQL migrations.
- [x] CloudFormation database initialization Custom Resource.
- [x] PostgreSQL repository using `pgxpool`.
- [x] TLS connection with RDS certificate verification.
- [x] Application Lambda VPC and IAM configuration.
- [x] Replace the mock repository with PostgreSQL.
- [x] Deploy PostgreSQL-backed `GET /users`.
- [x] Verify endpoint response using API Gateway.
- [ ] Additional integration and regression tests (deferred).

### Stage 4 — Infrastructure as Code Comparison

- [x] Define equivalent architectural components in Terraform modules (offline educational implementation).
- [x] Document major CloudFormation / Terraform differences and lifecycle semantics.
- [x] Validate Terraform locally with locked providers.
- [ ] Test Terraform deployment in a separate AWS environment (intentionally deferred).
- [ ] Compare real Terraform State and live resources (not possible without applying Terraform).

### Stage 5 — CI/CD

- [x] GitHub Actions workflow.
- [x] Automated Go testing and builds of all three Lambda entry points.
- [x] Automated CloudFormation template validation.
- [x] Automated Terraform formatting and static validation.
- [ ] Automated AWS deployment (deferred due to AWS Free Plan restrictions).


### CI/CD Deployment Limitations

GitHub Actions is configured to automatically validate Go code,
build all three Lambda entry points, run existing tests, lint CloudFormation
templates, and validate Terraform syntax/configuration without AWS deployment.

Automated deployment to AWS is currently deferred due to IAM and
Service Control Policy (SCP) restrictions on the AWS Free Plan account.

AWS resources are deployed manually using the Makefile and
CloudFormation. Database infrastructure changes require explicit
review and execution of CloudFormation Change Sets.

No long-lived AWS access keys are stored in GitHub Actions.