# DebugApiV2

This API is used to debug an API in a specified environment. The API caller must have the permissions required for accessing this API.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/debug/{{api_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Instance ID.
  --method
    required    string    body    API request method.
  --mode
    required    string    body    Debugging mode.
     - DEVELOPER: Debugging the definition of an API that has not been published.
     - MARKET: Debugging the definition of an API purchased from the marketplace
     - CONSUMER: Debugging the definition of an API that has been published in a specified environment
     > In DEVELOPER mode, the API caller must be the API provider.
    
     In MARKET mode, the API caller must be the API purchaser or owner.
    
     In CONSUMER mode, the API caller must be the API provider or has been authorized to access the API in a specific environment.
  --path
    required    string    body    Request path of the API, starting with a slash (/) and containing up to 1024 characters.
     > The request path must meet path requirements so that it can be correctly decoded after percent-encoding.
  --scheme
    required    string    body    API request protocol.
     - HTTP
     - HTTPS
  --app_key
    optional    string    body    AppKey used in the debugging request.
  --app_secret
    optional    string    body    AppSecret used in the debugging request.
  --body
    optional    string    body    Message body, with a maximum length of 2,097,152 bytes.
  --domain
    optional    string    body    Access domain name of the API. If no value is specified, one of the following default values will be used based on the setting of mode:
     - For DEVELOPER, the subdomain name of the API group will be used.
     - For MARKET the domain name of the API group allocated by the marketplace will be used.
     - For CONSUMER, the subdomain name of the API group will be used.
  --header.{*}.[N]
    optional    array<string>    body    Header parameters, with each value being a character string array. Each parameter name must meet the following requirements:
     - Contains letters, digits, periods (.), or hyphens (-).
     - Starts with a letter, with a maximum of 32 bytes.
     - Case-insensitive and cannot start with X-Apig- or X-Sdk-.
     - Case-insensitive and cannot be X-Stage.
     - Case-insensitive and cannot be X-Auth-Token or Authorization when mode is set to MARKET or CONSUMER.
     > Each header name is normalized before use. For example, x-MY-hEaDer is normalized as X-My-Header.
  --query.{*}.[N]
    optional    array<string>    body    Query strings, with each value being a character string array. Each parameter name must meet the following requirements:
     - Contains letters, digits, periods (.), hyphens (-), or underscores (_).
     - Starts with a letter, with a maximum of 32 bytes.          -
     - Case-insensitive and cannot start with X-Apig- or X-Sdk-.
     - Case-insensitive and cannot be X-Stage.
  --stage
    optional    string    body    Running environment specified by the debugging request. This parameter is available only if mode is set to CONSUMER. If this parameter is not specified, the following default value is used:
     - CONSUMER RELEASE
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA DebugApiV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA DebugApiV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_key": "string",
    "app_secret": "string",
    "body": "string",
    "domain": "string",
    "header": {
      "{*}": [
        {}
      ]
    },
    "method": "GET",
    "mode": "string",
    "path": "string",
    "query": {
      "{*}": [
        {}
      ]
    },
    "scheme": "string",
    "stage": "string"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA DebugApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  latency
    integer    Debugging duration in milliseconds.
  log
    string    Debugging logs.
  request
    string    Body of the debugging request.
  response
    string    Body of the debugging response, with a maximum of 2,097,152 bytes. Any content beyond this threshold will be truncated.
     Any content beyond the length limit will be truncated, and text [TRUNCATED] will be added to the response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "latency": 5,
  "log": "",
  "request": "GET /test/mock HTTP/1.1\r\nHost: c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com\r\nUser-Agent: APIGatewayDebugClient/1.0\r\nX-Apig-Mode: debug\r\n\r\n",
  "response": "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\nContent-Type: application/json\r\nDate: Mon, 03 Aug 2020 02:51:22 GMT\r\nServer: api-gateway\r\nX-Apig-Latency: 0\r\nX-Apig-Ratelimit-Api: remain:99,limit:100,time:1 minute\r\nX-Apig-Ratelimit-Api-Allenv: remain:14999,limit:15000,time:1 second\r\nX-Request-Id: d4ec6e33148bdeffe8f55b43472d1251\r\n\r\nmock success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:mode. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 3a955b791bd24b1c9cd94c745f8d1aad does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
