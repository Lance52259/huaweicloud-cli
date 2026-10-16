# AsyncInvokeReservedFunction

This API is used to execute a function asynchronously and return reserved instance IDs. It is suitable for clients that execute a time-consuming task but do not need to wait for the execution result. A reserved instance ID will be returned for this API. If the instance is abnormal, you can delete it based on its ID. Note that this API is only available for whitelisted users.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/reserved-invocations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN.
  --{*}
    optional    object    body    Function execution request body, in JSON format.
```

## Examples

1. Run `hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "{*}": "value"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  instance_id
    string    Reserved instance ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance_id": "048bad9b-96ae-45ad-8f12-4061a744ef9d"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
