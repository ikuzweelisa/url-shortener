build:
	@echo "Building..."
	@go build -o main cmd/api/main.go
# Run the application
start:
	@go run cmd/api/main.go

clean:
	@echo "Cleaning..."
	@rm -f main
# Live Reload
run:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. install it first"  ; \
            exit 1; \
        fi
