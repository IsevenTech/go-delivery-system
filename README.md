# Go Delivery System — versão 4 finalizada (MVP local)

Painel web de gestão de pedidos com API em Go e persistência PostgreSQL. Inclui criação e pesquisa de pedidos, atribuição de entregador, valor em euros, método e estado de pagamento, alteração do estado da entrega e indicadores do painel.

## O que foi acrescentado nesta versão

- Campos de entregador, valor do pedido, método de pagamento e estado do pagamento.
- Actualização independente do estado da entrega e do pagamento.
- Pesquisa por cliente, endereço ou entregador.
- Indicadores para pedidos pendentes, em andamento, entregues, cancelados e pagamentos pendentes.
- Migração automática e aditiva da tabela `orders`: os novos campos são adicionados com valores predefinidos, sem apagar os pedidos existentes.
- Interface responsiva para computador e telemóvel.

## Iniciar no Mac

Pré-requisitos: Docker Desktop aberto e Go 1.23 ou superior.

Na pasta do projecto, execute:

```bash
./iniciar-postgres.sh
```

O script inicia o PostgreSQL, configura `DATABASE_URL` e inicia a API. Abra http://localhost:8080 e mantenha o Terminal aberto enquanto utilizar o sistema.

## Preservação dos dados

O PostgreSQL utiliza o volume Docker `postgres_data`. Para parar os serviços sem apagar os dados, use `Control + C` no Terminal da API e depois:

```bash
docker compose down
```

**Não execute `docker compose down -v`** se quiser preservar os pedidos. A actualização da aplicação não precisa recriar o volume.

## API

- `GET /orders` — listar pedidos.
- `POST /orders` — criar pedido. Campos: `customer`, `address`, `delivery_person`, `amount_cents`, `payment_method` (`cash`, `card`, `online`) e `payment_status` (`pending`, `paid`).
- `PATCH /orders/{id}` — alterar estado (`pending`, `in_progress`, `delivered`, `cancelled`).
- `PATCH /orders/{id}/payment` — alterar estado do pagamento (`pending`, `paid`, `refunded`).

## Credenciais locais de desenvolvimento

- Base de dados: `delivery`
- Utilizador: `delivery`
- Palavra-passe: `delivery123`
- Porta: `5432`

Estas credenciais são apenas para desenvolvimento local.

## Limites antes de publicar na internet

Esta versão é um MVP local. Ainda precisa de autenticação e perfis de acesso, protecção de segredos, HTTPS, cópias de segurança testadas e configuração de produção antes de ser exposta publicamente. O registo de pagamentos é apenas controlo administrativo; não processa cartões nem recebe dinheiro.
