# Деплой WordPicker на AWS + Tailscale + iPhone (PWA)

Эта инструкция описывает, как развернуть **WordPicker** на своём сервере AWS так, чтобы приложение было:
- **полностью приватным** (не торчит в публичный интернет — порты `80` и `443` закрыты);
- **доступным по настоящему HTTPS** с валидным TLS-сертификатом внутри вашей личной сети Tailscale (`https://<имя-сервера>.<ваш-tailnet>.ts.net`);
- **установленным на iPhone как нативное PWA-приложение** на экране «Домой» с защищёнными `HttpOnly` / `Secure` сессионными cookie.

---

## Архитектура

```text
iPhone (Tailscale App + Safari PWA)
        │
        │  WireGuard-туннель + HTTPS (TLS-сертификат Tailscale)
        ▼
Tailscale Serve (:443) на сервере AWS
        │
        │  http://127.0.0.1:3000 (только локально)
        ▼
Docker-контейнер WordPicker (Go + React PWA + SQLite WAL, ~25 МБ образ, ~15 МБ RAM)
        │
        ▼
Docker Volume: wordpicker_data (/app/data/wordpicker.db)
```

---

## Шаг 1. Создайте сервер в AWS (EC2 или Lightsail)

### Вариант A: AWS EC2
1. Перейдите в **EC2 → Launch Instance**.
2. **AMI**: `Ubuntu Server 24.04 LTS` (HVM).
3. **Тип инстанса**:
   - `t4g.micro` (ARM64, 2 vCPU, 1 ГБ RAM) — оптимален по цене и производительности;
   - либо `t3.micro` (x86_64, 2 vCPU, 1 ГБ RAM).
   > Статический Go-бинарник (`CGO_ENABLED=0`) на `alpine:3.21` и образ `tailscale/tailscale` полностью поддерживают обе архитектуры (`arm64` и `amd64`) и потребляют минимум RAM (~15 МБ).
4. **Диск (Storage)**: `15–20 ГБ gp3` (этого с огромным запасом хватит на ОС, Docker и десятки тысяч карточек).
5. **Security Group (Firewall)**:
   - **НЕ открывайте порты `80`, `443` и `3000` в публичный интернет!**
   - Оставьте открытым **только SSH (`22/tcp`)** — желательно с источником `My IP`.
   - *Продвинутый вариант:* после подключения Tailscale можно включить **Tailscale SSH** (`sudo tailscale up --ssh`) и **удалить даже правило для порта 22** из Security Group — тогда у сервера вообще не будет ни одного открытого входящего порта в интернете.

### Вариант B: AWS Lightsail
1. Создайте инстанс **Linux/Unix → OS Only → Ubuntu 24.04 LTS** (тариф с 1 ГБ RAM вполне достаточен).
2. В разделе **Networking → IPv4 Firewall** удалите правила `HTTP (80)` и `HTTPS (443)`, оставив только `SSH (22)`.

Подключитесь к серверу по SSH:
```bash
ssh -i ~/.ssh/your-key.pem ubuntu@<PUBLIC_IP>
```

---

## Шаг 2. Установите Docker и Tailscale на Ubuntu 24.04 LTS

Обновите систему и установите официальный **Docker Engine + Docker Compose v2**:

```bash
sudo apt-get update
sudo apt-get install -y ca-certificates curl gnupg git

# Официальный репозиторий Docker
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Разрешаем пользователю ubuntu запускать docker без sudo
sudo usermod -aG docker "$USER"
newgrp docker

# Проверка установки
docker --version
docker compose version
```

Установите **Tailscale** и подключите сервер к вашему tailnet:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up --hostname=wordpicker
```

> Команда выведет ссылку вида `https://login.tailscale.com/a/...` — откройте её в браузере и подтвердите подключение устройства.
> Если хотите заходить на сервер по SSH только через Tailscale, используйте `sudo tailscale up --hostname=wordpicker --ssh`.

---

## Шаг 3. Включите MagicDNS и HTTPS Certificates в Tailscale

Это **обязательный шаг** для корректной работы iPhone PWA и `Secure`-cookie:

1. Откройте [Tailscale Admin Console → DNS](https://login.tailscale.com/admin/dns).
2. Включите **MagicDNS** (Enable MagicDNS).
3. В разделе **HTTPS Certificates** нажмите **Enable HTTPS**.

**Зачем это нужно?**
- Safari на iOS корректно устанавливает PWA (иконка, полноэкранный режим без адресной строки, стабильное хранение сессий) только по **доверенному HTTPS**.
- WordPicker настроен с `TRUST_PROXY=true` и `COOKIE_SECURE=auto`: когда запрос приходит через Tailscale Serve по HTTPS (`X-Forwarded-Proto: https`), сервер автоматически выставляет флаг `Secure` на `HttpOnly`-cookie `wp_session`.

---

## Шаг 4. Скопируйте проект и запустите WordPicker

Перенесите репозиторий на сервер (через `git clone` или `scp`/`rsync`):

```bash
git clone <URL_ВАШЕГО_РЕПОЗИТОРИЯ> ~/wordpicker
cd ~/wordpicker
```

Создайте файл `.env` на основе примера (при желании можно оставить значения по умолчанию):

```bash
cp .env.example .env
```

Содержимое `.env` для первого запуска:
```env
PORT=3000
TRUST_PROXY=true
COOKIE_SECURE=auto
SESSION_TTL_DAYS=30
ALLOW_REGISTRATION=true
```

Соберите и запустите контейнер:

```bash
docker compose up -d --build
```

Проверьте, что контейнер запущен и прошёл `healthcheck`:

```bash
docker compose ps
curl -s http://127.0.0.1:3000/api/health
# Ожидаемый ответ: {"ok":true,"algorithm":"FSRS-5"}
```

> По умолчанию `docker-compose.yml` привязывает порт к `127.0.0.1:3000`, поэтому приложение недоступно из внешней сети напрямую — только локально для Tailscale Serve.

---

## Шаг 5. Опубликуйте приложение по HTTPS внутри Tailscale

### Вариант 1 (рекомендуемый — самый простой): Tailscale на хосте

Выполните на сервере одну команду:

```bash
sudo tailscale serve --bg 3000
```

Tailscale автоматически выпустит валидный TLS-сертификат Let's Encrypt для вашего приватного адреса и выведет URL вида:

```text
https://wordpicker.<ваш-tailnet>.ts.net (tailnet only)
|-- / proxy http://127.0.0.1:3000
```

Проверить статус публикации:
```bash
tailscale serve status
```

Конфигурация `tailscale serve --bg` сохраняется между перезагрузками сервера.

### Вариант 2 (альтернативный): контейнерный Tailscale Sidecar

Если вы не хотите устанавливать Tailscale на хост, в `docker-compose.yml` уже предусмотрен опциональный профиль `tailscale` и конфиг `deploy/tailscale-serve.json`:

1. В [Tailscale Admin Console → Settings → Keys](https://login.tailscale.com/admin/settings/keys) создайте **Auth key** (лучше Reusable или обычный для постоянной машины; убедитесь, что MagicDNS и HTTPS включены).
2. Добавьте в `.env`:
   ```env
   TS_AUTHKEY=tskey-auth-xxxxxxxxxxxx
   TS_HOSTNAME=wordpicker
   ```
3. Запустите оба сервиса вместе:
   ```bash
   docker compose --profile tailscale up -d --build
   ```
4. Проверьте логи sidecar-контейнера:
   ```bash
   docker compose --profile tailscale logs -f tailscale
   ```

В `deploy/tailscale-serve.json` явно задано `"AllowFunnel": { "${TS_CERT_DOMAIN}:443": false }`, поэтому приложение доступно **строго внутри вашего tailnet** и никогда не публикуется наружу.

---

## Шаг 6. Установка WordPicker на iPhone (PWA)

1. Установите приложение **Tailscale** из App Store на iPhone, войдите в тот же аккаунт и включите VPN-туннель.
2. Откройте **Safari** (важно использовать именно Safari, а не Chrome/Telegram WebView) и перейдите по вашему адресу:
   ```text
   https://wordpicker.<ваш-tailnet>.ts.net
   ```
3. Зарегистрируйте свой аккаунт (и аккаунты близких, если планируете пользоваться вместе).
4. Нажмите кнопку **Поделиться** (квадрат со стрелкой вверх внизу экрана).
5. Прокрутите вниз и выберите **На экран «Домой»** (*Add to Home Screen*) → **Добавить**.
6. Теперь на рабочем столе iPhone появилась иконка **WordPicker** — приложение открывается во весь экран без панели Safari, с поддержкой тёмной/светлой темы и жестов iOS.

---

## Шаг 7. Закройте регистрацию новых аккаунтов

После того как вы создали свой аккаунт (и все нужные вам аккаунты), отключите открытую регистрацию:

1. Откройте `.env` и измените строку:
   ```env
   ALLOW_REGISTRATION=false
   ```
2. Примените изменения без пересборки образа:
   ```bash
   docker compose up -d
   ```

Теперь существующие пользователи по-прежнему входят по email и паролю, а попытка зарегистрировать новый аккаунт вернёт `403`. Чтобы позже добавить ещё одного пользователя, временно верните `ALLOW_REGISTRATION=true`, перезапустите `docker compose up -d`, создайте аккаунт и снова переключите на `false`.

---

## Шаг 8. Резервное копирование и восстановление `wordpicker.db`

SQLite в WordPicker работает в режиме **WAL** (`journal_mode = WAL`), поэтому обычное `cp` на работающей базе может скопировать несогласованное состояние. Ниже приведены два гарантированно безопасных способа.

### Способ A: Горячий безопасный бэкап без остановки сервера (рекомендуется)

Используем встроенную команду SQLite `VACUUM INTO` прямо внутри работающего контейнера (утилита `sqlite3` уже включена в образ):

```bash
mkdir -p ~/backups
BACKUP_FILE="wordpicker-$(date +%Y%m%d-%H%M%S).db"

# Создаём консистентную копию базы внутри контейнера
docker exec wordpicker sqlite3 /app/data/wordpicker.db "VACUUM INTO '/tmp/backup.db';"

# Копируем файл на хост и удаляем временную копию в контейнере
docker cp wordpicker:/tmp/backup.db "$HOME/backups/$BACKUP_FILE"
docker exec wordpicker rm -f /tmp/backup.db

ls -lh "$HOME/backups/$BACKUP_FILE"
```

### Способ B: Полный бэкап Docker-тома (с краткой остановкой)

```bash
mkdir -p ~/backups
cd ~/wordpicker

docker compose stop wordpicker
docker run --rm \
  -v wordpicker_wordpicker_data:/data:ro \
  -v "$HOME/backups":/backup \
  alpine tar czf "/backup/wordpicker-volume-$(date +%Y%m%d-%H%M%S).tar.gz" -C /data .
docker compose start wordpicker
```

> Примечание: фактическое имя Docker volume можно проверить командой `docker volume ls | grep wordpicker_data`.

### Восстановление из файла `.db` (из Способа A)

```bash
cd ~/wordpicker
BACKUP_PATH="$HOME/backups/wordpicker-YYYYMMDD-HHMMSS.db"

# 1. Останавливаем приложение
docker compose stop wordpicker

# 2. Заменяем базу и удаляем старые WAL/SHM-файлы
docker run --rm \
  -v wordpicker_wordpicker_data:/data \
  -v "$BACKUP_PATH":/restore.db:ro \
  alpine sh -c "rm -f /data/wordpicker.db /data/wordpicker.db-wal /data/wordpicker.db-shm && cp /restore.db /data/wordpicker.db && chown 1000:1000 /data/wordpicker.db"

# 3. Запускаем приложение
docker compose start wordpicker
docker compose logs --tail=20 wordpicker
```

### Восстановление из архива `.tar.gz` (из Способа B)

```bash
cd ~/wordpicker
ARCHIVE_PATH="$HOME/backups/wordpicker-volume-YYYYMMDD-HHMMSS.tar.gz"

docker compose stop wordpicker
docker run --rm \
  -v wordpicker_wordpicker_data:/data \
  -v "$ARCHIVE_PATH":/backup.tar.gz:ro \
  alpine sh -c "rm -rf /data/* && tar xzf /backup.tar.gz -C /data && chown -R 1000:1000 /data"
docker compose start wordpicker
```

> Совет: периодически копируйте файлы из `~/backups/` в AWS S3 или на свой компьютер (`scp`) и при желании добавьте горячий бэкап в `crontab` раз в сутки.

---

## Обновление и диагностика

Обновление до новой версии кода:
```bash
cd ~/wordpicker
git pull
docker compose up -d --build
```

Полезные команды диагностики:
```bash
# Статус контейнера и healthcheck
docker compose ps

# Логи сервера
docker compose logs -f wordpicker

# Проверка Tailscale и HTTPS-прокси
tailscale status
tailscale serve status
```
