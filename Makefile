.PHONY: deploy
deploy:
	@set -e; \
	su www -c 'git pull && cd server && go build -o ./main ./main.go && npm run build' \
	supervisorctl restart tryon: