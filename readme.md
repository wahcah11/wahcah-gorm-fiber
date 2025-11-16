# mempersiapkan seluruh folder dan script tambahan
- mkdir -p cmd/server config internal/{database,model,dto/{request,response},repository,service,controller,router,middleware,util} pkg
- podman run --rm -v .:/app -w /app golang:1.25-alpine go mod init project_wahcah
- podman-compose logs -f app -> history air
- podman-compose up -d --build -> run compose podman
- podman-compose up down -> hapus compose podman

# pemahaman :
1. Main.go
2. Controler
3. Route
4. Model
5. DTO
6. repository
7. service


# masalah
1. jika update model wajib restart server karena building database.
