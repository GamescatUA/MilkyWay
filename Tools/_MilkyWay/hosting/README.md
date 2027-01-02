# Оновлення MilkyWay після раунду

[Publish](../../../.github/workflows/publish.yml) збирає клієнт і сервер Linux x64 з `master`.
GitHub Actions передає архіви до Robust.Cdn через SSH. CDN оновлює маніфест і сповіщає SS14.Watchdog.
Гра оголошує оновлення в чаті. Після раунду гравці бачать причину відключення.
Watchdog завантажує нову збірку й запускає сервер. Якщо гравців немає, гра чекає
`update.restart_delay` секунд (типово 20). Підключення гравця скасовує цей таймер.

## Підготовка Linux x64

Приклад для одного сервера із systemd, OpenSSH, Git, Go 1.25+ і .NET SDK 10.
Для резервних копій SQLite встановіть `sqlite3`. Якщо вже маєте `mw-linux-amd64`
з артефакту `mw-cli`, використайте його замість збірки Go.
Перевірте наявність ASP.NET Core 10 через `dotnet --list-runtimes`. CDN орієнтований на .NET 9.
Параметр `--roll-forward Major` дозволяє запустити його на .NET 10 за відсутності .NET 9.
Служби використовують `/usr/bin/dotnet`.
Потрібне окреме доменне ім’я для HTTPS, доступне також із самого сервера.

Виконайте з кореня MilkyWay під звичайним користувачем. Замініть `cdn.example.org` на власний домен.
Збирати ці два інструменти потрібно лише під час встановлення або оновлення самих інструментів.

```bash
set -e
work=$(mktemp -d)
git clone https://github.com/space-wizards/Robust.Cdn.git "$work/cdn"
git -C "$work/cdn" checkout --detach 954ef2404baec43a4b2446fb3e804ee417e27fb1
git clone https://github.com/space-wizards/SS14.Watchdog.git "$work/watchdog"
git -C "$work/watchdog" checkout --detach d62e1ade00ff7483fd78a6f104fa20cacbd4e0df
dotnet publish "$work/cdn/Robust.Cdn" -c Release -o "$work/cdn-out"
dotnet add "$work/watchdog/SS14.Watchdog" package YamlDotNet --version 18.1.2
dotnet publish "$work/watchdog/SS14.Watchdog" -c Release -o "$work/watchdog-out"
go -C Tools/MilkyWay build -o "$work/mw" ./cmd/mw
sudo install -m 755 "$work/mw" /usr/local/bin/mw
sudo /usr/local/bin/mw server install cdn.example.org "$work/cdn-out" "$work/watchdog-out"
```

Команда створює облікові записи `mw-cdn` і `mw-game`, два незалежні токени та служби.
Вона залишає служби вимкненими. За наявності інсталяції команда припиняє роботу без перезапису.
Для оновлення самої CLI достатньо замінити `/usr/local/bin/mw`.

## Доступ до CDN

У блоці HTTPS для домену CDN в nginx дозвольте лише потрібні маршрути.
Залиште порти 27691 і 5000 на локальному інтерфейсі. Публічний URL потрапляє до архівів під час публікації.

```nginx
location ~ ^/fork/milkyway/(manifest|version/[^/]+/(manifest|download|file/[^/]+))$ {
    proxy_pass http://127.0.0.1:27691;
}
location / { return 404; }
```

Створіть окремий обліковий запис SSH `ss14-publish` на сервері.
Згенеруйте для GitHub окрему пару ключів Ed25519 без пароля за межами репозиторію.
Додайте відкритий ключ до `~ss14-publish/.ssh/authorized_keys` з такими обмеженнями.

```text
restrict,port-forwarding,permitopen="127.0.0.1:27691",command="/bin/false" ssh-ed25519 PUBLIC_KEY
```

Для цього користувача в sshd задайте `AllowTcpForwarding local` та `AllowStreamLocalForwarding no`.
Перевірте конфігурацію через `sshd -t` перед перезавантаженням налаштувань SSH.

## GitHub → Settings → Secrets and variables → Actions

| Тип | Назва | Значення |
| --- | --- | --- |
| Variable | `PUBLISH_SSH_HOST` | DNS-ім’я або IP сервера SSH без імені користувача |
| Variable | `PUBLISH_SSH_PORT` | Порт SSH (типово 22). Для іншого порту вкажіть хост у known_hosts як `[хост]:порт` |
| Secret | `PUBLISH_SSH_KEY` | Повний приватний ключ для `ss14-publish` |
| Secret | `PUBLISH_SSH_KNOWN_HOSTS` | Рядок `ім’я-хоста ssh-ed25519 ключ` з тим самим хостом і ключем із `/etc/ssh/ssh_host_ed25519_key.pub` сервера |
| Secret | `PUBLISH_TOKEN` | Значення `Manifest__Forks__milkyway__UpdateToken` з `/etc/milkyway/cdn.env` |
| Variable | `PUBLISH_ENABLED` | `true` після перевірки ручного запуску |

Токен Watchdog залишається на сервері. Зберігайте резервні копії секретів поза Git.
Розклад запускає збірку щодня о 04:00 UTC, тобто о 06:00 за фіксованим UTC+2.
Початок залежить від черги GitHub. Ручна публікація працює і з вимкненим розкладом.

## Перехід з ручного запуску

1. Запустіть `sudo systemctl enable --now milkyway-cdn`. Перевірте `sudo journalctl -u milkyway-cdn -n 50`.
2. Коли workflow потрапить у `master`, виберіть Actions → Publish → Run workflow → master.
   Звірте SHA з `https://cdn.example.org/fork/milkyway/manifest`. Перевірте доступність URL архіву Linux із сервера.
   Перший запис про недоступний Watchdog очікуваний, доки його службу вимкнено.
3. Дочекайтеся кінця раунду. Зупиніть старий процес і його автозапуск. Зробіть резервну копію
   конфігурації, даних і бази. Збережіть стару збірку для відновлення.
4. У `/srv/milkyway/watchdog/instances/milkyway/` перенесіть копію конфігурації як `config.toml`
   і копію каталогу даних як `data/`. Надайте `mw-game` доступ до цих копій.
   Перевірте абсолютні шляхи, параметри БД та змінні середовища попереднього запуску.
   Для SQLite перенесіть файл бази разом із даними. Для PostgreSQL збережіть підключення до чинної бази.
   Перевірте `status.enabled = true`. Порт HTTP статусу має збігатися з `ApiPort` у конфігурації Watchdog (1212).
5. Запустіть `sudo systemctl enable --now milkyway-watchdog`. Перевірте
   `sudo journalctl -fu milkyway-watchdog`, вхід через лаунчер і збережені профілі.
6. Опублікуйте новий коміт під час раунду. Перевірте оголошення, завершення раунду, повідомлення
   про відключення й автоматичний запуск з новим SHA у відповіді `/info`. Повторна публікація
   того самого SHA має пропустити завантаження без нового перезапуску.

## Керування

GitHub Actions викликає `mw publish` із кореня репозиторію. Команда використовує `GITHUB_SHA`,
секрети й параметри SSH з таблиці. Вона передає лише `release/SS14.Client.zip` і
`release/SS14.Server_linux-x64.zip`. Успіх підтверджує появу SHA в маніфесті.

На хості після переходу на Watchdog доступні такі команди.

| Команда | Дія |
| --- | --- |
| `mw server status` | Показує раунд, кількість гравців і збірку з локального порту 1212. |
| `sudo -u mw-game mw server update` | Повторює запит перевірки оновлень, якщо CDN не зміг сповістити Watchdog. |
| `sudo -u mw-game mw server backup /srv/milkyway/watchdog/backup-001` | Копіює конфігурацію та дані в новий каталог. Створює знімок SQLite через `.backup` і перевіряє його цілісність. |
| `sudo -u mw-game mw server rollback SHA` | Просить Watchdog встановити вказану збірку під час перезапуску. Вкажіть повний 40-символьний SHA з маніфесту. |

Перед відкатом вимкніть розклад і перевірте сумісність схеми БД. Відкат збірки не змінює БД.
Команда резервного копіювання розрахована на `data/preferences.db`. Для PostgreSQL створіть
окрему копію через `pg_dump`. Використовуйте копію лише після успішного завершення команди.

## Повернення до ручного запуску

Для відновлення вимкніть розклад. Виконайте `sudo systemctl disable --now milkyway-watchdog`.
Перевірте сумісність схеми БД зі старою збіркою перед її запуском. За потреби відновіть базу з копії,
враховуючи втрату змін після створення копії. Запустіть стару службу лише після звільнення порту.
