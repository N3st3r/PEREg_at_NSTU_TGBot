# PEREg_at_NSTU_TGBot
Бот для записи студентов НГТУ на дисциплину "Физическая культура". Web-App является портом официального приложения для записи, которое находится в боте для мессенджера MAX.

# Установка

Самим оптимальным решением, которое дальше будет использоваться как пример, будет хостинг сервисом serverless-контейнер (CaaS) в Yandex Cloud (его выбор обоснован тем, что на серверах НГТУ стоит региональное ограничение и принимает запросы исключительно от российских провайдеров) 

## 1. Для начала зайти в @BotFather, создать нового бота/использовать текущего через мини-приложение, получить токен бота и скопировать (см. на рисунки ниже)   
<img width="379" height="429" alt="image" src="https://github.com/user-attachments/assets/9195f869-26e3-4f40-b246-ca1a75a42de7" />
<img width="381" height="684" alt="image" src="https://github.com/user-attachments/assets/06494910-25d1-46d8-b28f-03293c223494" />
<img width="375" height="204" alt="image" src="https://github.com/user-attachments/assets/6260430a-b93c-4fcd-b03c-3392a3b63844" />

## 2. Вход в Yandex Cloud (https://yandex.cloud/ru)

Вход происходит, как обычно, через Яндексовскую почту либо же через номер (см. на рисунки ниже). Если нет аккаунта, то просто зарегистрируйтесь

<img width="428" height="298" alt="image" src="https://github.com/user-attachments/assets/749f4426-88c3-47a9-b20b-c2a3e2959976" />
<img width="423" height="672" alt="image" src="https://github.com/user-attachments/assets/569b11f8-7cea-49fb-adc5-61fee70fd29d" />

## 3. Панель управления в Yandex Cloud

В нём необходимо привязать платёжный аккаунт (даже учитывая, что будем использовать только бесплатный тариф). Для этого нужно в правом верхнем углу нажать на "Платёжный аккаунт не привязан" и потом на "Привязать платёжный аккаунт". Указываем рабочую почту, на которую придёт код подтверждения, а также "способ оплаты" (на скриншотах выбран неверный вариант и дальше 4.9 пункта вас не пропустят, поэтому выбираем "Привязать карту") (см. на рисунки ниже). 

<img width="452" height="236" alt="image" src="https://github.com/user-attachments/assets/3bb58049-9222-401e-ad30-26dae624afa4" />
<img width="894" height="697" alt="image" src="https://github.com/user-attachments/assets/75da8d5c-f45e-4088-b107-bb758a7d597d" />
<img width="484" height="156" alt="image" src="https://github.com/user-attachments/assets/43783616-29a5-463f-8b26-02c29ba9ab4d" />
<img width="714" height="507" alt="image" src="https://github.com/user-attachments/assets/63f3d713-160e-4f5f-8ece-d34e3572d2bf" />


P.S. Привязанная карта нужна для стандартной активации платёжного аккаунта (деньги не спишутся)

## 4. Управление Yandex Cloud через CLI (powershell)

### 4.1 Для дальнейшей работы удобнее всего будет установленный [Docker Desktop](https://www.docker.com/products/docker-desktop/) и работа с Yandex Cloud через CLI. Для этого открываем PowerShell через папку проекта (для этого архив репозитория и распакуйте), в нём же устанавливаем [Yandex Cloud CLI](https://yandex.cloud/ru/docs/cli/operations/install-cli?utm_referrer=https%3A%2F%2Fwww.google.com%2F#windows-x86_1). (см. на рисунки ниже)

<img width="750" height="80" alt="image" src="https://github.com/user-attachments/assets/fc644f8a-1187-42c6-ab21-cc0d9ed69a43" />
<img width="953" height="136" alt="image" src="https://github.com/user-attachments/assets/8173d592-9df5-4bf5-9b52-d010b4e4604c" />

### 4.2 Впоследствии закройте и заново откройте PowerShell в папке проекта (или проверьте, что путь к yc.exe попал в переменную среды PATH), затем выполните: ```yc version```

### Команда должна вывести версию установленного клиента (см. результат на рисунок ниже):
<img width="587" height="37" alt="image" src="https://github.com/user-attachments/assets/dc33c1a3-f497-466a-b0d9-887eb3a010b1" />

### 4.3 Выполните yc init (для первого аккаунта) либо создайте отдельный профиль, если в системе уже настроен другой аккаунт: ```yc config profile create <имя>``` и ```yc init --profile <имя>.```

<img width="862" height="233" alt="image" src="https://github.com/user-attachments/assets/c64d4ef8-3a5a-41fa-b361-867a7a1ae779" />

### 4.4 После этого откроется окно с авторизацией вашего аккаунта на Yandex Cloud, и после в консоли вам выдаст выбор облака для работы (если одно, то выбирайте то, которое по умолчанию) и конфигурирование зоны доступности (отказывайтесь или выбирайте по умолчанию, ибо в нашем случае они никак не влияют) (см. на рисунок ниже):
<img width="1136" height="258" alt="image" src="https://github.com/user-attachments/assets/fd6b8e98-abbd-4e3c-bb96-5a577cc0bf4e" />

### 4.5 Далее необходимо создать сервисный аккаунт, если всё делаете буквально с нуля. Для этого вводим команду с названием нашего сервисного аккаунта (см. результат на рисунок ниже): 

```yc iam service-account create --name <Имя>```

<img width="1050" height="102" alt="image" src="https://github.com/user-attachments/assets/0594448a-9158-4097-b2e2-6b3dd79984dc" />

P.S. Название может быть любое (от 3 до 63 символов), главное чтобы в нём только были строчная латиница, цифры и дефисы.

### 4.6 Следом выдаём необходимые роли (container-registry.images.puller для того, чтобы тянуть образ из Registry, serverless-containers.editor для того, чтобы управлять ресурсами/развёртыванием и container-registry.images.pusher для того, чтобы отправлять уже собранный Docker-образ в реестр) (см. результат на рисунке ниже):

```yc resource-manager folder add-access-binding <folder_id> --role container-registry.images.puller --subject "serviceAccount:<id сервисного аккаунта>"``` \
```yc resource-manager folder add-access-binding <folder_id> --role serverless-containers.editor --subject "serviceAccount:<id сервисного аккаунта>"``` \
```yc resource-manager folder add-access-binding <folder_id> --role container-registry.images.pusher --subject "serviceAccount:<id сервисного аккаунта>"```

<img width="1049" height="96" alt="image" src="https://github.com/user-attachments/assets/bd3373f2-0e35-4b21-8075-6de82baa5d9c" />

P.S. folder_id можно получить из вывода предыдущего пункта в консоли либо же командой ```yc config get folder-id```

### 4.7 Потом создаём реестр для хранения Docker-образов. 

Для этого вводим команду с рабочим названием (см. результат на рисунке ниже):

```yc container registry create --name <Имя>```

<img width="1034" height="115" alt="image" src="https://github.com/user-attachments/assets/b0b018a3-846b-48a3-8214-797c1136b2d3" />


Он нужен, чтобы принять собранный образ (cr.yandex/<Идентификатор_реестра>/<Название_образа>:<название_тега (опционально, просто для того, чтобы легче было ориентироваться)>) и отдать его сервисному аккаунту при развёртывании ревизии Docker-контейнера в Serverless Containers.

### 4.8 После настраиваем локальный Docker для работы с реестрами. 

Вводим следующую команду (см. результат на рисунке ниже):

```yc container registry configure-docker```

<img width="1038" height="52" alt="image" src="https://github.com/user-attachments/assets/139768dc-b593-4f38-9082-48a7614faba4" />

### 4.9 Далее по Dockerfile, который находится у нас в папке проекта, собираем Docker-образ, в котором будет храниться наш бот для Serverless Container. Для этого убеждаемся, что Docker Desktop запущен и мы в него авторизовались, а в Powershell'е прописываем следующую команду (см. результат на рисунках ниже):

```docker build --provenance=false -t cr.yandex/<Идентификатор_реестра>/<Название_образа>:<название_тега> .```

<img width="1423" height="449" alt="image" src="https://github.com/user-attachments/assets/7cd9ac3a-7683-408d-a365-b55b70e3e7bb" />
<img width="983" height="237" alt="image" src="https://github.com/user-attachments/assets/ab245789-6abc-40c4-8477-791031d5b579" />


P.S. --provenance=false нужен для совместимости с Yandex Cloud Serverless Containers, т.к. Docker автоматически создаёт служебный манифест на 1кб с метаданными, которые фиксируют происхождение образа

### 4.10 Следовательно отправляем Docker-образ в реестр Container Registry

Выполняем следующую команду (см. результат на рисунке ниже):

```docker push cr.yandex/<Идентификатор_реестра>/<Название_образа>:<название_тега>```

<img width="984" height="82" alt="image" src="https://github.com/user-attachments/assets/720f6cc7-2521-4578-aea1-4907e3156d65" />

### 4.11 Затем создаём сам Serverless Container, который  будет принимать HTTPS-запросы от телеграма, автоматически запускать наш Docker-образ и "засыпать" при отсутствии нагрузки

Для него существует отдельная команда (см. результат на рисунке ниже):

```yc serverless container create --name <Имя>```

<img width="850" height="115" alt="image" src="https://github.com/user-attachments/assets/47fbf57a-0417-4fe5-9443-01151809b640" />

P.S. Также, как и в предыдущих пунктах название может быть любое (от 3 до 63 символов), главное чтобы в нём только были строчная латиница, цифры и дефисы.

### 4.12 Вслед за этим разворачиваем первую ревизию созданного Serverless Container, т.е. привязываем к нему наш Docker-образ из реестра

Выполняем следующую команду (см. результат на рисунке ниже):

```yc serverless container revision deploy --container-name <Имя_контейнера> `
--image cr.yandex/<Идентификатор_реестра>/<Название_образа>:<название_тега>  `
--cores <Кол-во ядер процессора (оптимально: 1)> `
--core-fraction <Задаем оптимальную долю производительности процессора (по умолчанию 25, но чем ниже доля vCPU, тем меньше расход квоты)> `
--memory <Кол-во используемой ОЗУ (оптимально 256MB, но хватит и 128MB)> `
--concurrency <максимальное кол-во одновременных операций (формально лимитировано на 10, но можно повысить в разделе "Квоты" и подраздела "Serverless Container" - "Количество одновременных запросов в каждой зоне доступности")> `
--execution-timeout <тайм-аут выполнения (оптимально 30s)> `
--service-account-id <Идентификатор сервисного аккаунта, который мы создавали в пункте 4.5> `
--environment "BOT_TOKEN=<Токен тг бота (пункт №1)>,WEBHOOK_SECRET=<Случайная строка, сам ключ нужен для того, чтобы защититься от поддельных запросов>,WEBAPP_URL=https://<Идентификатор_контейнера>.containers.yandexcloud.net/"```

<img width="1199" height="469" alt="image" src="https://github.com/user-attachments/assets/08566d97-3245-47fe-90ab-3600703d351b" />

### 4.13 Дальше открываем публичный доступ к контейнеру, разрешая вызывать его по HTTPS без IAM-токена Yandex Cloud, чтобы серверы Telegram могли отправлять запросы на наш webhook без авторизации со стороны облака.

В Powershell'е вбейте (см. результат на рисунке ниже):

```yc serverless container allow-unauthenticated-invoke <Имя>```

<img width="997" height="41" alt="image" src="https://github.com/user-attachments/assets/92e99389-8204-4a58-9a12-422ac597548a" />

### 4.14 Затем связываем Telegram-бота с запущенным контейнером в Yandex Cloud.

Выполните следующую команду (см. результат на рисунке ниже):

```curl.exe -X POST "https://api.telegram.org/bot<Токен_тг_бота>/setWebhook" -F "url=https://<Идентификатор_контейнера>.containers.yandexcloud.net/webhook" -F "secret_token=<Ваш секретный ключ для вебхука (см. Пункт 4.12)>"```

<img width="1200" height="66" alt="image" src="https://github.com/user-attachments/assets/509d1ebe-5775-4ef0-a936-d9e16a2a1018" />

## 5. После того, как запустили сервер: заходим в своего бота тг и вводим команду /start. Должно вывестись соответствующее кнопка с надписью от бота (см. на рисунок ниже):

<img width="638" height="174" alt="image" src="https://github.com/user-attachments/assets/f3746423-3402-4962-aed1-8bc927149692" />


Готово!

    
