# DeleteTerminalsBindingDesktops

Deletes a terminal-desktop binding configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/terminals/binding-desktops/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id_list.[N]
    optional    array<string>    body    Policy ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace DeleteTerminalsBindingDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteTerminalsBindingDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "id_list": [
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
hcloud Workspace DeleteTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result_list.[N].id
    string    ID of the policy to be deleted.
  result_list.[N].delete_result_code
    string    Result code of the deletion operation.
  result_list.[N].delete_result_msg
    string    Result of the deletion operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result_list": [
    {
      "delete_result_code": "WKS.00000000",
      "delete_result_msg": "success",
      "id": "abcdfxxxxxfghjxxxxxxjkl"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
