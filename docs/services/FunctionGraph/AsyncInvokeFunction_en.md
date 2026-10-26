# AsyncInvokeFunction

This API is used to execute a function asynchronously.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/invocations-async`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph AsyncInvokeFunction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph AsyncInvokeFunction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph AsyncInvokeFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
