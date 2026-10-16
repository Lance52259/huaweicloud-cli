# InvokeFunction

This API is used to execute a function synchronously. Clients must wait for explicit responses to their requests from the function. Responses are returned only after function invocation is complete.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/invocations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-CFF-Request-Version
    optional    string    header    Response body format. Options: v0 and v1.
    - v0: text format.
    - v1: JSON format. Select this format when using an SDK.
  --X-Cff-Instance-Memory
    optional    string    header    Set the memory specifications used by this execution function, options:
    128,256,512,768,1024,1280,1536,1792,2048,2560,3072,3584,4096,8192,10240
  --X-Cff-Log-Type
    optional    string    header    Options: tail (4 KB logs will be returned) and null (no logs will be returned).
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --{*}
    optional    object    body    Function execution request body, in JSON format.
```

## Examples

1. Run `hcloud FunctionGraph InvokeFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph InvokeFunction --skeleton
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
hcloud FunctionGraph InvokeFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  result
    string    Function execution result.
  log
    string    Function execution log.
  status
    integer    Function execution status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Hello message: {\"k\": \"v\"}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
