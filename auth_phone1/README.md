# auth_phone1

 Version: 0.9.1

 Author  :

 date    : 2026/12/12

 update : 2026/12/13

***

Laravel Go , Auth Phone example

* phone app: Google Authenticator
* go version go1.27.0 linux/amd64
* Linux

***
* setup
```
sudo apt update
# oathtool は curl テスト用(スマホ不要)
sudo apt install -y postgresql curl jq oathtool
```

* lib-add
```
go get github.com/jackc/pgx/v5 github.com/skip2/go-qrcode golang.org/x/crypto/bcrypt
go mod tidy
```

***
* .env
```
DATABASE_URL=postgres://root:admin@localhost:5432/mydb

#PHONE_AUTH
OTP_ISSUER='MyService'
```
***
* start
```
laravel migrate
laravel dev
```
***
### blog

https://zenn.dev/knaka0209/scraps/439879a451041a

