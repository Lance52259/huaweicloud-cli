# ModifyService

Modify service catalogs.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"name": "aaa","protocol": null,"host": null,"port": 0,"retries": 0,"path": null,"contextPath": "aaa","connectTimeout": 0,"writeTimeout": 0,"readTimeout": 0}" -X PATCH "https://{endpoint}/silvan/rest/v1.0/services/vpn"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PATCH /silvan/rest/v1.0/services/{{service_name}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --service_name
    required    string    path    Indicates the service name.
  --context_path
    required    string    body    Indicates the prefix added to the URI when a request is sent in the service UI package. he value is a string of 0 to 255 characters without < or >.
  --host
    required    string    body    The host of the service
  --path
    required    string    body    Indicates the service path, The value is a string of 0 to 1024 characters without < or >.
  --port
    required    integer    body    Indicates the port used by the service for external development.
  --protocol
    required    string    body    Indicates the protocol type supported by the service.  The value can be http or https. The default value is https.
  --retries
    required    integer    body    Number of retry times after the request fails. The default value is 3 and the maximum value is 5.
  --connect_timeout
    optional    integer    body    Indicates the time required for setting up the connection with the upstream service, in milliseconds. The default value is 60000.
  --read_timeout
    optional    integer    body    Indicates the timeout interval (in milliseconds) between two consecutive read operations for  sending the request to the upstream server. The default value is 60000.
  --write_timeout
    optional    integer    body    Indicates the timeout interval (in milliseconds) between two consecutive write operations for  sending the request to the upstream service. The default value is 60000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "connect_timeout": 1,
    "context_path": "value",
    "host": "value",
    "path": "value",
    "port": 1,
    "protocol": "value",
    "read_timeout": 1,
    "retries": 1,
    "write_timeout": 1
  },
  "path": {
    "service_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "31faf634-6ba0-440d-b07a-13ba4cb79205"
}
```

## Common Error Codes

No built-in error code data for this service.
