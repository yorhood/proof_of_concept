SHELL := /bin/bash
.PHONY: all check build size security functional warm cold report clean

all:
	./scripts/run_all.sh
check:
	./scripts/00_check_tools.sh
build:
	./scripts/01_build.sh
size:
	./scripts/02_size.sh
security:
	./scripts/03_security.sh
functional:
	./scripts/07_functional.sh
warm:
	./scripts/04_startup_warm.sh
cold:
	RUNS=$${COLD_RUNS:-3} ./scripts/05_startup_cold.sh
report:
	./scripts/06_report.sh
clean:
	-docker rm -f poc-registry 2>/dev/null
	-docker rmi -f $$(docker images 'poc-app' -q) 2>/dev/null
	-docker rmi -f $$(docker images 'localhost:5000/poc-app' -q) 2>/dev/null
	find results -type f ! -name .gitkeep -delete
