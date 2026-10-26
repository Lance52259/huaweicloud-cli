# DeleteserviceDiscoveryRules

This API is used to delete a service discovery rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/inv/servicediscoveryrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --appRulesIds
    required    array<string>    query    Discovery rule ID. Multiple IDs need to be separated by commas (,). The parameter cannot be empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "appRulesIds": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  errorCode
    string    Response code.
  errorMessage
    string    Response message.
  responseStatus
    integer    Response status code (no longer used).
  id.[N]
    array<string>    Service discovery rule ID list. This parameter is used during cross-AZ configuration synchronization.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG.INV.2000000",
  "errorMessage": null,
  "id": []
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "SVCSTG.INV.40000118",
  "errorMessage": "Request param is invalid",
  "trace_id": ""
}
```
### Error response example (HTTP 404)

```json
{
  "errorCode": "SVCSTG.INV.4040000",
  "errorMessage": "Inventory does not exists",
  "id": []
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
