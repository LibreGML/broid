# wechat certs (local / server only)

Place `apiclient_cert.pem`, `apiclient_key.pem`, and `pub_key.pem` here on the machine that runs payments.

These files are gitignored. Keep copies in the offline secrets backup and on the production host mount (`./certs/wechat` in compose).
