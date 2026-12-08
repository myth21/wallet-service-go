# Dockerfile for building and running the wallet service
FROM golang:1.27-alpine AS builder

# Рабочая директория внутри контейнера
WORKDIR /app

# Копируем файлы управления зависимостями
COPY go.mod ./
COPY go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код проекта
COPY . .

# CGO_ENABLED=0 отключает использование C-библиотек, что делает бинарный файл полностью статическим и переносимым. 
# GOOS=linux указывает, что мы собираем бинарный файл для операционной системы Linux.
# -o wallet указывает имя выходного бинарного файла, который будет создан в текущей рабочей директории.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o wallet ./cmd/wallet

# Второй этап сборки: создаем минимальный образ на основе Alpine Linux
FROM alpine:3.22

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Создаём системную группу и пользователя без возможности входа в систему
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Копируем скомпилированный бинарный файл из предыдущего этапа сборки
COPY --from=builder /app/wallet ./wallet

# Передаём владение приложением созданному пользователю
RUN chown appuser:appgroup /app/wallet

# Запускаем приложение от имени appuser, а не root
USER appuser

# Указываем порт, который будет использоваться приложением внутри контейнера
EXPOSE 8080

# Указываем команду, которая будет выполняться при запуске контейнера
CMD ["./wallet"]