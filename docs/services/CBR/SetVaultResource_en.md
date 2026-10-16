# SetVaultResource

This API is used to enable or disable auto backup for a vault.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/vaults/{{vault_id}}/set-resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --action
    required    string    body    Action for setting vault resources
  --resource_ids.[N]
    required    array<string>    body    IDs of the resources to be set
```

## Examples

1. Run `hcloud CBR SetVaultResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR SetVaultResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR SetVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  set_resource_ids.[N]
    array<string>    IDs of the resources set in this operation
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "set_resource_ids": [
    "2b076f26-391f-40fa-bf71-a798940facbb",
    "dfx76f26-391f-40fa-bf71-a798940facaa"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
