# DeleteTerminalsBindingDesktops

Deletes a terminal-desktop binding configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/terminals/binding-desktops/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id_list.[N]
    optional    array<string>    body    Policy ID.
```

## Examples

1. Run `hcloud Workspace DeleteTerminalsBindingDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteTerminalsBindingDesktops --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace DeleteTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
