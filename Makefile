
.DEFAULT_GOAL := help

# AWS configuration
REGION ?= eu-north-1
PROFILE ?= default

# AWS resources
LAMBDA_NAME := go-get-users
DB_ADMIN_LAMBDA_NAME := go-users-db-admin
NETWORK_STACK := go-users-network
DATABASE_STACK := go-users-database
LAMBDA_STACK := go-users-lambda
ARTIFACT_BUCKET ?= go-users-artifacts-artifactsbucket-uwftpliq3dni

# Paths
BUILD_DIR := build
DB_ADMIN_BUILD_DIR := $(BUILD_DIR)/db-admin
TERRAFORM_DB_ADMIN_BUILD_DIR := $(BUILD_DIR)/db-admin-terraform
TERRAFORM_DIR := infrastructure/terraform
TERRAFORM ?= terraform
CLOUDFORMATION_DIR := infrastructure/cloudformation
NETWORK_TEMPLATE := $(CLOUDFORMATION_DIR)/network.yaml
DATABASE_TEMPLATE := $(CLOUDFORMATION_DIR)/database.yaml
LAMBDA_TEMPLATE := $(CLOUDFORMATION_DIR)/lambda.yaml

AWS := aws --profile $(PROFILE) --region $(REGION) --no-cli-pager

.PHONY: help fmt vet test check build package build-db-admin package-db-admin \
        build-db-admin-terraform package-db-admin-terraform \
        terraform-fmt-check terraform-validate terraform-check \
        clean validate validate-network validate-database validate-lambda \
        upload upload-db-admin deploy-lambda deploy plan-database \
        deploy-network status status-network status-database status-lambda \
        database-change-sets database-events db-admin-logs \
        invoke api-url logs

help:
	@echo "Go Lambda Users — available commands:"
	@echo "  make fmt                   Format Go code"
	@echo "  make vet                   Run go vet"
	@echo "  make test                  Run Go tests"
	@echo "  make check                 Run go vet and tests"
	@echo "  make build                 Build GET /users Lambda (Linux ARM64)"
	@echo "  make package               Create build/function.zip"
	@echo "  make build-db-admin        Build DB admin Lambda (Linux ARM64)"
	@echo "  make package-db-admin      Create build/db-admin/function.zip"
	@echo "  make build-db-admin-terraform    Build Terraform DB admin Lambda (Linux ARM64)"
	@echo "  make package-db-admin-terraform  Create build/db-admin-terraform/function.zip"
	@echo "  make terraform-fmt-check   Verify Terraform formatting (read-only)"
	@echo "  make terraform-validate    Initialize locally and validate Terraform (no AWS deployment)"
	@echo "  make terraform-check       Run formatting and validation checks for Terraform"
	@echo "  make validate              Validate all three CloudFormation templates"
	@echo "  make validate-network      Validate network.yaml"
	@echo "  make validate-database     Validate database.yaml"
	@echo "  make validate-lambda       Validate lambda.yaml"
	@echo "  make upload                Upload GET /users Lambda ZIP to S3"
	@echo "  make upload-db-admin       Upload DB admin Lambda ZIP to S3"
	@echo "  make deploy-network        Deploy network stack (explicit operation)"
	@echo "  make plan-database         Upload DB admin ZIP and PREPARE database Change Set"
	@echo "  make database-change-sets  List database Change Sets"
	@echo "  make database-events       Show recent database stack events"
	@echo "  make deploy-lambda         Deploy API Gateway + GET /users Lambda"
	@echo "  make deploy                Check Go and deploy API Lambda only"
	@echo "  make status                Show status of all three stacks"
	@echo "  make status-network        Show network stack status"
	@echo "  make status-database       Show database stack status"
	@echo "  make status-lambda         Show API Lambda stack status"
	@echo "  make invoke                Invoke GET /users Lambda directly"
	@echo "  make api-url               Show GET /users URL"
	@echo "  make logs                  Show GET /users Lambda logs"
	@echo "  make db-admin-logs         Show DB admin Lambda logs"
	@echo "  make clean                 Remove local build artifacts"
	@echo ""
	@echo "AWS overrides: REGION=eu-north-1 PROFILE=default ARTIFACT_BUCKET=..."

# ==========================================
# Go
# ==========================================

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

check: vet test

build:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
		go build -tags lambda.norpc \
		-o $(BUILD_DIR)/bootstrap ./cmd/lambda

package: build
	rm -f $(BUILD_DIR)/function.zip
	cd $(BUILD_DIR) && zip -q -j function.zip bootstrap

build-db-admin:
	mkdir -p $(DB_ADMIN_BUILD_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
		go build -tags lambda.norpc \
		-o $(DB_ADMIN_BUILD_DIR)/bootstrap ./cmd/db-admin

package-db-admin: build-db-admin
	rm -f $(DB_ADMIN_BUILD_DIR)/function.zip
	cd $(DB_ADMIN_BUILD_DIR) && zip -q -j function.zip bootstrap

# Terraform uses a separate invocation event, so it must have its own ZIP.
# This never uploads the artifact or invokes the Lambda.
build-db-admin-terraform:
	mkdir -p $(TERRAFORM_DB_ADMIN_BUILD_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
		go build -tags lambda.norpc \
		-o $(TERRAFORM_DB_ADMIN_BUILD_DIR)/bootstrap ./cmd/db-admin-terraform

package-db-admin-terraform: build-db-admin-terraform
	rm -f $(TERRAFORM_DB_ADMIN_BUILD_DIR)/function.zip
	cd $(TERRAFORM_DB_ADMIN_BUILD_DIR) && zip -q -j function.zip bootstrap

# Safe, local-only Terraform checks. No plan, apply, or destroy.
# -lockfile=readonly ensures validation cannot silently rewrite the provider lock file.
terraform-fmt-check:
	$(TERRAFORM) -chdir=$(TERRAFORM_DIR) fmt -check -recursive

terraform-validate:
	$(TERRAFORM) -chdir=$(TERRAFORM_DIR) init -backend=false -input=false -lockfile=readonly
	$(TERRAFORM) -chdir=$(TERRAFORM_DIR) validate

terraform-check: terraform-fmt-check terraform-validate

clean:
	rm -rf $(BUILD_DIR)

# ==========================================
# CloudFormation validation
# ==========================================

validate: validate-network validate-database validate-lambda

validate-network:
	$(AWS) cloudformation validate-template \
		--template-body file://$(NETWORK_TEMPLATE)

validate-database:
	$(AWS) cloudformation validate-template \
		--template-body file://$(DATABASE_TEMPLATE)

validate-lambda:
	$(AWS) cloudformation validate-template \
		--template-body file://$(LAMBDA_TEMPLATE)

# ==========================================
# S3 artifacts (content-addressed ZIP keys)
# ==========================================

upload: package
	@set -eu; \
	CODE_HASH=$$(shasum -a 256 $(BUILD_DIR)/function.zip | awk '{print $$1}'); \
	CODE_KEY="lambda/$$CODE_HASH.zip"; \
	echo "Uploading s3://$(ARTIFACT_BUCKET)/$$CODE_KEY"; \
	$(AWS) s3 cp $(BUILD_DIR)/function.zip \
		"s3://$(ARTIFACT_BUCKET)/$$CODE_KEY"

upload-db-admin: package-db-admin
	@set -eu; \
	CODE_HASH=$$(shasum -a 256 $(DB_ADMIN_BUILD_DIR)/function.zip | awk '{print $$1}'); \
	CODE_KEY="db-admin/$$CODE_HASH.zip"; \
	echo "Uploading s3://$(ARTIFACT_BUCKET)/$$CODE_KEY"; \
	$(AWS) s3 cp $(DB_ADMIN_BUILD_DIR)/function.zip \
		"s3://$(ARTIFACT_BUCKET)/$$CODE_KEY"

# ==========================================
# Deployment
# ==========================================

# Network is an explicit operation. Review stack impact before invoking.
deploy-network: validate-network
	$(AWS) cloudformation deploy \
		--template-file $(NETWORK_TEMPLATE) \
		--stack-name $(NETWORK_STACK) \
		--no-fail-on-empty-changeset

# IMPORTANT: this prepares a Change Set; it DOES NOT execute it.
# Creating/updating DatabaseInitialization runs SQL against RDS.
# Review changes and execute the selected Change Set manually.
plan-database: check validate-database upload-db-admin
	@set -eu; \
	CODE_HASH=$$(shasum -a 256 $(DB_ADMIN_BUILD_DIR)/function.zip | awk '{print $$1}'); \
	CODE_KEY="db-admin/$$CODE_HASH.zip"; \
	$(AWS) cloudformation deploy \
		--template-file $(DATABASE_TEMPLATE) \
		--stack-name $(DATABASE_STACK) \
		--parameter-overrides \
			ArtifactBucket="$(ARTIFACT_BUCKET)" \
			AdminArtifactKey="$$CODE_KEY" \
			MigrationVersion="$$CODE_HASH" \
		--capabilities CAPABILITY_IAM \
		--no-execute-changeset \
		--no-fail-on-empty-changeset
	@echo "Database Change Set prepared only. Run 'make database-change-sets' and inspect it before execution."

deploy-lambda: validate-lambda upload
	@set -eu; \
	CODE_HASH=$$(shasum -a 256 $(BUILD_DIR)/function.zip | awk '{print $$1}'); \
	CODE_KEY="lambda/$$CODE_HASH.zip"; \
	$(AWS) cloudformation deploy \
		--template-file $(LAMBDA_TEMPLATE) \
		--stack-name $(LAMBDA_STACK) \
		--parameter-overrides \
			ArtifactBucket="$(ARTIFACT_BUCKET)" \
			ArtifactKey="$$CODE_KEY" \
		--capabilities CAPABILITY_IAM \
		--no-fail-on-empty-changeset

deploy: check deploy-lambda
	@echo "API Lambda deployment completed. Database stack was not modified."

# ==========================================
# Stack inspection
# ==========================================

status: status-network status-database status-lambda

status-network:
	$(AWS) cloudformation describe-stacks \
		--stack-name $(NETWORK_STACK) \
		--query "Stacks[0].{Name:StackName,Status:StackStatus}" \
		--output table

status-database:
	$(AWS) cloudformation describe-stacks \
		--stack-name $(DATABASE_STACK) \
		--query "Stacks[0].{Name:StackName,Status:StackStatus}" \
		--output table

status-lambda:
	$(AWS) cloudformation describe-stacks \
		--stack-name $(LAMBDA_STACK) \
		--query "Stacks[0].{Name:StackName,Status:StackStatus}" \
		--output table

database-change-sets:
	$(AWS) cloudformation list-change-sets \
		--stack-name $(DATABASE_STACK) \
		--query "Summaries[].{Name:ChangeSetName,Status:Status,Execution:ExecutionStatus,Created:CreationTime}" \
		--output table

database-events:
	$(AWS) cloudformation describe-stack-events \
		--stack-name $(DATABASE_STACK) \
		--query "StackEvents[0:25].[Timestamp,LogicalResourceId,ResourceStatus,ResourceStatusReason]" \
		--output table

# ==========================================
# Lambda operations
# ==========================================

invoke:
	@mkdir -p $(BUILD_DIR)
	$(AWS) lambda invoke \
		--function-name $(LAMBDA_NAME) \
		--payload '{}' \
		--cli-binary-format raw-in-base64-out \
		--query "FunctionError" \
		$(BUILD_DIR)/response.json
	@python3 -m json.tool $(BUILD_DIR)/response.json
	@python3 -c 'import json,sys; d=json.load(open("$(BUILD_DIR)/response.json")); sys.exit(1 if isinstance(d,dict) and ("errorMessage" in d or "errorType" in d) else 0)'

api-url:
	@$(AWS) cloudformation describe-stacks \
		--stack-name $(LAMBDA_STACK) \
		--query "Stacks[0].Outputs[?OutputKey=='GetUsersUrl'].OutputValue | [0]" \
		--output text

logs:
	$(AWS) logs tail /aws/lambda/$(LAMBDA_NAME) --since 10m

db-admin-logs:
	$(AWS) logs tail /aws/lambda/$(DB_ADMIN_LAMBDA_NAME) --since 30m
