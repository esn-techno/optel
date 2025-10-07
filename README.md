# 🚀 OpenTelemetry API em Go

Este projeto foi desenvolvido como parte da **pós-graduação em Go** e tem como objetivo implementar **dois microsserviços em Go**, integrados e observáveis com **OpenTelemetry** e **Zipkin**, simulando um cenário de monitoramento distribuído.  

O sistema permite que o usuário envie um **CEP** (Serviço A), que é validado e encaminhado para o **Serviço B**, responsável por buscar a localização via **ViaCEP** e obter as informações de **temperatura atual** (em Celsius, Fahrenheit e Kelvin) usando uma API de clima como **WeatherAPI**.  
Todo o fluxo é rastreável por meio de **tracing distribuído**, facilitando a análise de performance e depuração entre os dois serviços.

---

## 📋 Funcionalidades

- ✅ Receber CEP via POST (`{"cep": "29902555"}`)
- ✅ Validar formato do CEP (8 dígitos, tipo string)
- ✅ Encaminhar CEP válido para o Serviço B
- ✅ Consultar cidade pelo ViaCEP
- ✅ Buscar temperatura atual (Celsius, Fahrenheit, Kelvin) via WeatherAPI
- ✅ Retornar dados formatados com cidade e temperaturas
- ✅ Implementar tracing distribuído OTEL + Zipkin
- ✅ Spans para mensuração de tempos de execução (CEP, temperatura)
- ✅ Retornos estruturados e tratados por código HTTP

---

## ⚙️ Pré-requisitos

Antes de iniciar, verifique se possui os seguintes itens instalados:

- [Docker](https://www.docker.com/)  
- [Docker Compose](https://docs.docker.com/compose/)  
- [Git](https://git-scm.com/)  

### 🔑 Obtenção da Chave WEATHER_API_KEY

O projeto utiliza a [WeatherAPI](https://www.weatherapi.com/) para consultar a temperatura da localidade.  
Para gerar sua chave de acesso (`WEATHER_API_KEY`), siga os passos:

1. Acesse [https://www.weatherapi.com/](https://www.weatherapi.com/).  
2. Crie uma conta gratuita em **Sign Up**.  
3. Após confirmar o e-mail, acesse o **Dashboard** da sua conta.  
4. Copie o valor da sua **API Key**.  
5. Adicione a chave ao arquivo `.env` conforme a seção de configuração abaixo.

---

### ⚙️ Configuração

### Criando o arquivo `.env`

Antes de executar o projeto, é necessário criar o arquivo `.env` com as variáveis de ambiente.  
Um modelo padrão já está disponível no repositório com o nome `.env-example`.

Para utilizá-lo, copie o conteúdo para um novo arquivo `.env`:

```bash
cp .env-example .env
```

---

Em seguida, edite o arquivo e defina suas credenciais. A principal variável necessária é a chave da WeatherAPI:

```ini
WEATHER_API_KEY="sua_chave_da_weatherapi_aqui"
```

---


## 📦 Instalação & Execução

Clone o repositório e suba os containers com Docker Compose:

```bash
# Clonar o projeto
git clone https://github.com/esn-techno/optel
cd optel

# Subir os containers
docker-compose up --build -d

# Verificar se os serviços estão rodando
docker-compose ps -a
```

---

## 🔧 Acessar o painel Zipkin

Após iniciar o ambiente com `docker-compose up -d`, o painel do **Zipkin** estará disponível em:

```http
http://localhost:9411

```
---

## 🔧 Exemplos de Uso com curl

Testar a API com envio de um CEP válido

```bash
curl -i -X POST http://localhost:8080/zipcode -H "Content-Type: application/json" -d '{"cep": "01001000"}'
```

Testar a API com envio de um CEP inexistente

```bash
curl -i -X POST http://localhost:8080/zipcode -H "Content-Type: application/json" -d '{"cep": "12345678"}'
```

Testar a API com envio de um CEP nulo

```bash
curl -i -X POST http://localhost:8080/zipcode -H "Content-Type: application/json" -d '{"cep": ""}'
```


## 📊 Códigos de Resposta HTTP

Todas as respostas da API seguem o padrão abaixo:

* **HTTP 200 OK** — Retorno para CEP válido, com as informações de cidade e temperatura (Celsius, Fahrenheit e Kelvin).  
* **HTTP 422 Unprocessable Entity** — Retorno para CEP inválido (formato incorreto ou diferente de 8 dígitos).  
* **HTTP 404 Not Found** — Retorno para CEP inexistente (não encontrado na base de dados da API ViaCEP).  

---


## 🏗️ Estrutura do Projeto

```ini
optel/
├───tests/
├───service-a/
│   ├───internal/
│   │   ├───handler/
│   │   └───otel/
│   └───cmd/
│       └───server/
└───service-b/
    ├───internal/
    │   ├───service/
    │   ├───handler/
    │   └───otel/
    └───cmd/
        └───server/
```

---

## 👉 Melhorias Futuras

* Implementar cache para respostas de CEP e temperatura
* Adicionar Prometheus para métricas customizadas
* Criar dashboard no Grafana para visualização de traces
* Adicionar logs estruturados com OTEL exporter
* Implementar retries com backoff exponencial no Serviço B

---


## 🐛 Solução de Problemas

```sh
# Verificar status do service-a
docker logs service-a
```

```sh
# Verificar logs da service-a
docker logs service-b
```

```sh
# Verificar logs do  com Zipkin
docker logs optel-zipkin-1
```

---

## ⚠️ Nota: Este projeto é um protótipo acadêmico para testes e desenvolvimento.
Não utilize em produção sem implementar as medidas de segurança adequadas.

---
