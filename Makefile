env:
	cp .env.auth.example .env.auth
	cp .env.api.example .env.api

rebuild:
	docker compose down
	docker compose up --build

run:
	docker compose up -d

rm-pg-storage:
	rm -rf ./out/be4.api.db
	rm -rf ./out/be4.auth.db

swag:
	swag init -g api/cmd/main.go

down:
	docker compose down

up:
	docker compose up
	
rmi:
	docker rmi be4-be4.api
	docker rmi be4-be4.auth

full-restart: down rm-pg-storage rmi up
	
