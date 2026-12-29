# PEREg_at_NSTU_TGBot
Бот для записи студентов НГТУ на дисциплину "Физическая культура". Web-App является портом официального приложения для записи, которое находится в боте для мессенджера MAX.

# Установка

Самим оптимальным решением, который дальше будет использоваться как пример, будет хостинг сервисом serverless-контейнер (CaaS) в Yandex Cloud (его выбор обоснован тем, что на серверах НГТУ стоит региональное ограничение и принимает исключительно Российские провайдеры) 

1. Для начала зайти в @BotFather, создать нового бота (см. рисунок 1)/использовать текущего (см. рисунок 2) через мини-приложение, получить токен бота и скопировать (см. рисунок 3)   
<img width="379" height="429" alt="image" src="https://github.com/user-attachments/assets/9195f869-26e3-4f40-b246-ca1a75a42de7" />
<img width="381" height="684" alt="image" src="https://github.com/user-attachments/assets/06494910-25d1-46d8-b28f-03293c223494" />
<img width="375" height="204" alt="image" src="https://github.com/user-attachments/assets/6260430a-b93c-4fcd-b03c-3392a3b63844" />

2. Вход в Yandex Cloud (https://yandex.cloud/ru)

Вход происходит, как обычно, через Яндексовскую почту либо же через номер (см. рисунок №4-5). Если нет аккаунта, то просто зарегистрируйте

<img width="428" height="298" alt="image" src="https://github.com/user-attachments/assets/749f4426-88c3-47a9-b20b-c2a3e2959976" />
<img width="423" height="672" alt="image" src="https://github.com/user-attachments/assets/569b11f8-7cea-49fb-adc5-61fee70fd29d" />

3. Панель управления в Yandex Cloud

В нём необходимо привязать платёжный аккаунт (даже учитывая, что будем использовать только бесплатный тариф) (см. рисунок №6). Для этого нужно в правом верхнем углу нажать на "Платёжный аккаунт не привязан" и потом на "Привязать платёжный аккаунт". (см. рисунок №6-7). Указываем рабочую почту, на которую придёт код подтверждения, а также "способ оплаты" (см. Рисунок №8). 

<img width="452" height="236" alt="image" src="https://github.com/user-attachments/assets/3bb58049-9222-401e-ad30-26dae624afa4" />
<img width="894" height="697" alt="image" src="https://github.com/user-attachments/assets/75da8d5c-f45e-4088-b107-bb758a7d597d" />
<img width="484" height="156" alt="image" src="https://github.com/user-attachments/assets/43783616-29a5-463f-8b26-02c29ba9ab4d" />

P.S. Привязанная карта нужна для стандартной активации платёжного аккаунта, если не хотите привязывать свою банковскую карту, то можно выбрать "Пополнение вручную" 

4. Управление Yandex Cloud через CLI (powershell)

4.1 Для дальнейшей работы удобнее всего будет установка [Docker Desktop](https://www.docker.com/products/docker-desktop/) и работа с Yandex Cloud через CLI. Для этого открываем powershell через папку проекта (см. Рисунок №X), в нём же устанавливаем [Yandex Cloud CLI](https://yandex.cloud/ru/docs/cli/operations/install-cli?utm_referrer=https%3A%2F%2Fwww.google.com%2F#windows-x86_1).

<img width="750" height="80" alt="image" src="https://github.com/user-attachments/assets/fc644f8a-1187-42c6-ab21-cc0d9ed69a43" />
<img width="953" height="136" alt="image" src="https://github.com/user-attachments/assets/8173d592-9df5-4bf5-9b52-d010b4e4604c" />

4.2 Далее закройте и заново откройте PowerShell в папке проекта (или проверьте, что путь к yc.exe попал в переменные среды), затем выполните: yc version

Команда должна вывести версию установленного клиента (см. на рисунок ниже):
<img width="587" height="37" alt="image" src="https://github.com/user-attachments/assets/dc33c1a3-f497-466a-b0d9-887eb3a010b1" />

4.3 Выполните yc init (для первого аккаунта) либо создайте отдельный профиль, если в системе уже настроен другой аккаунт: yc config profile create <имя> и yc init --profile <имя>.

<img width="862" height="233" alt="image" src="https://github.com/user-attachments/assets/c64d4ef8-3a5a-41fa-b361-867a7a1ae779" />

4.4 После откроется окно с авторизацией вашего аккаунта на Yandex Cloud, и после в консоли вам выдаст выбор облака для работы (если одно выбирайте по умолчанию) и конфигурирование зоны доступности (отказывайтесь или выбирайте по умолчанию, ибо в нашем случае они никак не влияют) (см. на рисунок ниже):
<img width="1136" height="258" alt="image" src="https://github.com/user-attachments/assets/fd6b8e98-abbd-4e3c-bb96-5a577cc0bf4e" />

4.5 Далее необходимо создать сервисный аккаунт, если всё делаете буквально с нуля. Для этого вводим команду с названием нашего реестра (см. результат на рисунок ниже): 

yc iam service-account create --name <Имя>
<img width="1050" height="102" alt="image" src="https://github.com/user-attachments/assets/0594448a-9158-4097-b2e2-6b3dd79984dc" />

P.S. Название может быть любое (от 3 до 63 символов), только чтобы в нём были строчная латиница, цифры и дефисы.

4.6 После выдаём необходимые роли (container-registry.images.puller для того, чтобы тянуть образ из Registry и serverless-containers.editor для того, чтобы управлять ресурсами/развёртыванием) (см. результат на рисунке ниже):

yc resource-manager folder add-access-binding <folder_id> --role container-registry.images.puller --subject "serviceAccount:<id сервисного аккаунта>"
yc resource-manager folder add-access-binding <folder_id> --role serverless-containers.editor --subject "serviceAccount:<id сервисного аккаунта>"

<img width="1049" height="96" alt="image" src="https://github.com/user-attachments/assets/bd3373f2-0e35-4b21-8075-6de82baa5d9c" />

4.7 Далее создаём реестр для хранения Docker-образов. Для этого вводим команду с рабочим названием (см. результат на рисунке ниже):

yc container registry create --name <Имя>

<img width="1034" height="115" alt="image" src="https://github.com/user-attachments/assets/b0b018a3-846b-48a3-8214-797c1136b2d3" />

Он нужен, чтобы принять собранный образ (cr.yandex/<Индетификатор_реестра>/<Название_реестра>:<название_тега (опционально, просто для того, чтобы легче было ориентироваться)>) и отдать его сервисному аккаунту при развёртывании ревизии Docker-контейнера в Serverless Containers.

4.8 После настраиваем локальный Docker для работу с реестрами. Вводим следующую команду (см. результат на рисунке ниже):

yc container registry configure-docker 

<img width="1038" height="52" alt="image" src="https://github.com/user-attachments/assets/139768dc-b593-4f38-9082-48a7614faba4" />

4.9 Далее по Docker-файлу, который находится у нас в проекте, собираем Docker-образ, в котором будет храниться наш бот для Serverless Container. Для этого запускаемся уже в авторизованный Docker Desktop, а в powershell'е пишем (см. результат на рисунках ниже):

docker build --provenance=false -t cr.yandex/<Идентификатор_реестра>/<Название_образа>:<название_тега> .

<img width="1423" height="449" alt="image" src="https://github.com/user-attachments/assets/7cd9ac3a-7683-408d-a365-b55b70e3e7bb" />
<img width="983" height="237" alt="image" src="https://github.com/user-attachments/assets/ab245789-6abc-40c4-8477-791031d5b579" />

P.S. --provenance=false нужен для совместимости с yandex cloud serverless containers, т.к. Docker автоматически создаёт служебный манифест на 1кб с метаданными, которые фиксируют происхождение образа


   7. После того, как запустили сервер: заходим в своего бота тг и вводим команду /start. Должно вывестись соответствующее сообщение от бота (см. рис. X):

      <img width="447" height="117" alt="image" src="https://github.com/user-attachments/assets/d443fd77-a782-4602-b0ac-65d32deb6b41" />

Готово!

   
   Полученный URL вписать в строку (const API_BASE_URL = '';) в файле index.html, сохранить и повторить действия начиная со второго пункта в варианте №2 Frontend.
    
