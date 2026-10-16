# BatchUpdateVault

This API is used to batch modify all vaults in a project.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/vaults/batch-update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault.smn_notify
    optional    boolean    body    Exception notification function
  --vault.threshold
    optional    integer    body    Vault capacity threshold
```

## Examples

```bash
hcloud CBR BatchUpdateVault --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  updated_vaults_id.[N]
    array<string>    Vault ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "updated_vaults_id": [
    "79bd9daa-884f-4f84-b8fe-235d58cd927d"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
