.PHONY: help config-check validate-config collections bootstrap hardening hardening-check deploy

ANSIBLE_CONFIG := deploy/ansible/ansible.cfg
CONFIG_FILE := deploy/config.yml
CONFIG_EXAMPLE := deploy/config.example.yml

ANSIBLE := ANSIBLE_CONFIG=$(ANSIBLE_CONFIG) ansible
PLAYBOOK := ANSIBLE_CONFIG=$(ANSIBLE_CONFIG) ansible-playbook
PROJECT_ROOT := $(CURDIR)
CONFIG_ARGS := -e @$(CONFIG_FILE) -e "food_service_source_root=$(PROJECT_ROOT)"

help:
	@echo ""
	@echo "Food Service"
	@echo ""
	@echo "Available commands:"
	@echo ""
	@echo "  make deploy          - Full deploy: config check, collections, bootstrap if needed, hardening, project transfer, app + HTTPS"
	@echo "  make hardening       - Bootstrap if needed + base security + Docker"
	@echo "  make hardening-check - Dry-run hardening"
	@echo "  make validate-config - Check deploy/config.yml"
	@echo "  make config-check    - Check that deploy/config.yml exists"
	@echo "  make collections     - Install required Ansible Collections"
	@echo ""

config-check:
	@test -f "$(CONFIG_FILE)" || { \
		echo "Файл $(CONFIG_FILE) не найден."; \
		echo "Скопируйте $(CONFIG_EXAMPLE) в $(CONFIG_FILE) и заполните настройки:"; \
		echo "  cp $(CONFIG_EXAMPLE) $(CONFIG_FILE)"; \
		exit 1; \
	}

validate-config: config-check
	$(PLAYBOOK) -i localhost, $(CONFIG_ARGS) \
		deploy/ansible/playbooks/validate-config.yml

collections:
	ansible-galaxy collection install -r deploy/ansible/requirements.yml

bootstrap: config-check validate-config collections
	@echo "=== Проверка доступа к серверу ==="
	@if $(ANSIBLE) -i deploy/ansible/inventory/production.yml $(CONFIG_ARGS) all -m ping >/dev/null 2>&1; then \
		echo "deploy-пользователь уже доступен: bootstrap пропущен"; \
	elif $(ANSIBLE) -i deploy/ansible/inventory/bootstrap.yml $(CONFIG_ARGS) all -m ping >/dev/null 2>&1; then \
		echo "=== Bootstrap deploy user ==="; \
		$(PLAYBOOK) -i deploy/ansible/inventory/bootstrap.yml $(CONFIG_ARGS) \
			deploy/ansible/playbooks/bootstrap-user.yml; \
	else \
		echo "Нет SSH-доступа ни под bootstrap-пользователем, ни под deploy-пользователем." >&2; \
		echo "Проверьте vps_ip, SSH-ключ и ssh_public_key_path в $(CONFIG_FILE)." >&2; \
		exit 1; \
	fi

hardening: bootstrap
	@echo "=== Hardening server ==="
	$(PLAYBOOK) -i deploy/ansible/inventory/production.yml $(CONFIG_ARGS) \
		deploy/ansible/playbooks/hardening.yml

hardening-check: config-check validate-config collections
	$(PLAYBOOK) -i deploy/ansible/inventory/production.yml $(CONFIG_ARGS) \
		deploy/ansible/playbooks/hardening.yml \
		--check

deploy: hardening
	@echo "=== Transfer project and deploy application ==="
	$(PLAYBOOK) -i deploy/ansible/inventory/production.yml $(CONFIG_ARGS) \
		deploy/ansible/playbooks/deploy.yml
