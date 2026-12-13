module starlet.sylvester.net

go 1.26.0

require github.com/julienschmidt/httprouter v1.3.0

require github.com/lib/pq v1.10.2

require (
	github.com/sylvesterogoe/jsonlog v0.0.0-20231206194259-c94bf021440f
	golang.org/x/time v0.3.0
)

require (
	github.com/go-mail/mail/v2 v2.3.0
	github.com/sylvesterogoe/validator v0.0.0-20240106121610-7aaae6c98302
	golang.org/x/crypto v0.58.1-0.20261009181718-2f1f834330b2
)

require (
	github.com/joho/godotenv v1.5.1 // indirect
	gopkg.in/alexcesaro/quotedprintable.v3 v3.0.0-20150716171945-2caba252f4dc // indirect
	gopkg.in/mail.v2 v2.3.1 // indirect
)

replace starlet.sylvester.net/internal/data => ./internal/data

replace starlet.sylvester.net/internal/data/mailer => ./internal/data/mailer
