# AsyncInvokeFunction

This API is used to execute a function asynchronously.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/invocations-async`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Cff-Instance-Memory
    optional    string    header    Set the memory specifications used by this execution function, options:
    128,256,512,768,1024,1280,1536,1792,2048,2560,3072,3584,4096,8192,10240
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --{*}
    optional    object    body    Function execution request body, in JSON format.
```

## Examples

1. Run `hcloud FunctionGraph AsyncInvokeFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph AsyncInvokeFunction --skeleton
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
hcloud FunctionGraph AsyncInvokeFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "1167bf8c-87b0-43ab-8f5f-26b16c64f252"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
