.PHONY: deploy
deploy:
	ssh -p8022 root@62.234.44.80 "cd /data/web/tryon && su www -c 'git checkout . && git pull && cd web && npm i && npm run build && cd ../server && /usr/local/btgo/bin/go build -o ./main ./main.go' && supervisorctl restart tryon:"
