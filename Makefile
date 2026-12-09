.PHONY: generate serve test test-js

generate-only:
	@go run ./generator/main.go -output .out -cache .cache -config secrets.json

generate:
	@go run ./generator/main.go -wordpress -output .out -cache .cache -config secrets.json

serve:
	@python3 -m http.server 8000 --directory .out & \
	server_pid=$$!; \
	trap 'kill "$$server_pid" 2>/dev/null || true; wait "$$server_pid" 2>/dev/null || true' EXIT INT TERM; \
	python3 -m webbrowser -t http://127.0.0.1:8000/; \
	wait "$$server_pid"

test:
	go test ./...

test-js:
	node --test tests/main.test.js


upload: generate
	@rsync \
		-avz \
		.out/ \
		echeclus.uberspace.de:/var/www/virtual/floppnet/parkrun.freiburg.run/

upload-only: generate-only
	@rsync \
		-avz \
		.out/ \
		echeclus.uberspace.de:/var/www/virtual/floppnet/parkrun.freiburg.run/

