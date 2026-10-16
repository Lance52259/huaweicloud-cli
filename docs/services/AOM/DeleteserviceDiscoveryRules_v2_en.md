# DeleteserviceDiscoveryRules

This API is used to delete a service discovery rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/inv/servicediscoveryrules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --appRulesIds
    required    array<string>    query    Discovery rule ID. Multiple IDs need to be separated by commas (,). The parameter cannot be empty.
```

## Examples

1. Run `hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AOM DeleteserviceDiscoveryRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
