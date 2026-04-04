default_group := "dev"

alias u := unit-test
alias t := test
alias cr := create-resources
alias w := watch-tests
alias wf := watch-tests-fast

registry := "registry.k3s.machinology.internal:30500"

# show all available tasks
_default:
  @just --list

# initialise kubebuilder project
[group("kubebuilder setup")]
initialise-project name domain="machinology":
  kubebuilder init --domain {{domain}}.dev --repo github.com/{{domain}}/{{name}}

# create the api/crd
[group("kubebuilder setup")]
create-api kind:
  kubebuilder create api --group {{default_group}} --version v1alpha1 --kind {{kind}}

# create manifests
[group("kubebuilder")]
manifests:
  make manifests

# generate deepcopies
[group("kubebuilder")]
generate:
  make generate


# install resources
[group("k8s")]
install-resources:
  make install

# deploy controller
[group("k8s")]
deploy-controller tag="latest":
  make deploy IMG={{registry}}/$(basename "$(pwd)"):{{tag}}


# test e2e
[group("test")]
test-e2e:
  make test-e2e


# init module
[no-cd]
[group("go")]
init-module name="":
  go mod init {{name}}

# restore dependencies
[no-cd]
[group("go")]
restore:
  go mod tidy
  go mod download
  go mod verify

# format code
[no-cd]
[group("go quality")]
fmt:
  gofmt -w .
  goimports -w .

# lint code
[no-cd]
[group("go quality")]
lint:
  golangci-lint run

# lint and auto-fix issues
[no-cd]
[group("go quality")]
lint-fix:
  golangci-lint run --fix

# check for vulnerabilities
[no-cd]
[group("go security")]
vuln-check:
  go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# build solution
[no-cd]
[group("go")]
build:
  go build -v ./...

# build with optimizations for production
[no-cd]
[group("go")]
build-release:
  go build -ldflags="-s -w" -trimpath -v ./...

# run tests 
[no-cd]
[group("go test")]
unit-test limit_parallel="2":
  go test -v -p {{limit_parallel}} ./...

# run all tests with coverage
[no-cd]
[group("go test")]
unit-test-with-coverage:
  go test -cover -v ./...

# generate coverage report (HTML)
[no-cd]
[group("go test")]
generate-coverage:
  go test -coverprofile=coverage.out ./...
  go tool cover -html=coverage.out -o coverage.html
  @echo "Coverage report generated: coverage.html"

# show coverage in terminal
[no-cd]
[group("go test")]
coverage-report:
  go test -coverprofile=coverage.out ./...
  go tool cover -func=coverage.out

# run benchmarks
[no-cd]
[group("go test performance")]
benchmark:
  go test -bench=. -benchmem ./...

# run tests with race detector
[no-cd]
[group("go test performance")]
unit-test-with-race-detector:
  go test -race ./...

# run a specific test
[no-cd]
[group("go test")]
unit-test-one pattern:
  go test -v -run {{pattern}} ./...

# run module
[no-cd]
[group("go")]
run *ARGS:
  go run . {{ARGS}}

# clean build artifacts and caches
[no-cd]
[group("go")]
clean:
  go clean -cache -testcache -modcache
  rm -f coverage.out coverage.html

# display Go environment
[no-cd]
[group("go")]
info:
  @echo "Go version:"
  @go version
  @echo ""
  @echo "Go environment:"
  @go env GOPATH GOROOT GOOS GOARCH
  @echo ""
  @echo "Module info:"
  @go list -m all 2>/dev/null || echo "No module initialized"

# vet code for suspicious constructs
[no-cd]
[group("go security")]
vet:
  go vet ./...



# build docker image
[group("container")]
build-image tag="latest":
  make docker-build IMG={{registry}}/$(basename "$(pwd)"):{{tag}}

# push docker image
[group("container")]
push-image tag="latest":
  docker push {{registry}}/$(basename "$(pwd)"):{{tag}}

# list published images
[group("container")]
list-images:
  curl http://{{registry}}/v2/$(basename "$(pwd)")/tags/list


# generate and create manifests
[group("sdlc")]
create-resources: generate manifests

# run with hot reload (requires air)
[no-cd]
[group("sdlc")]
run-hot-reload:
  air

# test all
[group("sdlc")]
test limit_parallel="2": 
  @just unit-test {{limit_parallel}}
  @just test-e2e

# Watch for file changes and run tests with coverage (perfect for TDD + neovim)
# Only updates coverage.out when tests PASS - deletes it when tests FAIL
[no-cd]
[group("sdlc")]
watch-tests:
  watchexec -c -e go "go test -coverprofile=coverage.out ./... && echo '✓ Tests passed, coverage updated' || (rm -f coverage.out && echo '✗ Tests failed, coverage removed')"

# Watch tests without coverage (faster)
[no-cd]
[group("sdlc")]
watch-tests-fast:
  watchexec -c -e go "just test"

# run all quality checks (fmt, vet, lint, test)
[no-cd]
[group("sdlc")]
format-check: fmt vet lint test
  @echo "✅ All checks passed!"

# build and push image, then deploy controller to k8s
[group("sdlc")]
build-push-deploy-controller tag="latest":
  @just build-image {{tag}}
  @just push-image {{tag}}
  @just deploy-controller {{tag}}

