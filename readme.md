# mempersiapkan seluruh folder
mkdir -p cmd/server config internal/{database,model,dto/{request,response},repository,service,controller,router,middleware,util} pkg
podman run --rm -v .:/app -w /app golang:1.25-alpine go mod init project_wahcah


# pemahaman :
1. Controler
2. Route
3. Main.go
