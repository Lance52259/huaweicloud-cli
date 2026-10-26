# BatchDeleteWorkflows

This API is used to delete specified function flows.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/fgs/workflows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_urns.[N]
    required    array<string>    body    Flow URNs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph BatchDeleteWorkflows --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph BatchDeleteWorkflows --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "workflow_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph BatchDeleteWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success.[N]
    array<string>    URNs of successful flows.
  fail.[N].workflow_urn
    string    Unique flow URN.
  fail.[N].error_detail
    string    Error details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
