# Серверная часть

Здесь находятся Gateway, сервисы Identity, Catalog, Ordering и Payment, миграции, protobuf-контракты и средства запуска.

Инструкция настройки, контейнерного запуска, заполнения каталога, проверки покупки и тестирования приведена в [README проекта](../README.md).

Команды `make setup`, `make test`, `make vet`, `make build` и `make generate` выполняются из этого каталога. Для `make setup` необходимы Go 1.26.2 или новее и Python 3.
