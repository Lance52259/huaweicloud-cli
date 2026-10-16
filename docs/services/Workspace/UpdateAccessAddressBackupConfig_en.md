# UpdateAccessAddressBackupConfig

Modifies the backup configuration of a Workspace access address.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/access-config/address-backup`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_config.[N].backup_info.[N].address
    optional    string    body    Backup access address.
  --access_config.[N].backup_info.[N].address_custom
    optional    string    body    Tenant-defined backup access address.
  --access_config.[N].backup_info.[N].priority
    optional    integer    body    Priority. A smaller value indicates a higher priority. The value ranges from 1 to 255.
  --access_config.[N].backup_mode
    optional    string    body    Whether backup is enabled.
    - **ON**: enabled
    - **OFF**: disabled
  --access_config.[N].site_id
    optional    string    body    Site ID.
```

## Examples

1. Run `hcloud Workspace UpdateAccessAddressBackupConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessAddressBackupConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_config": [
      {
        "backup_info": [
          {
            "address": "value",
            "address_custom": "value",
            "priority": 1
          }
        ],
        "backup_mode": "value",
        "site_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAccessAddressBackupConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
