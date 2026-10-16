# ListAccessAddressBackupConfig

Obtains the backup configuration of a Workspace access address.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/access-config/address-backup`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListAccessAddressBackupConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_config.[N].site_id
    string    Site ID.
  access_config.[N].backup_mode
    string    Whether backup is enabled.
    - **ON**: enabled
    - **OFF**: disabled
  access_config.[N].backup_info.[N].priority
    integer    Priority. A smaller value indicates a higher priority. The value ranges from 1 to 255.
  access_config.[N].backup_info.[N].address
    string    Backup access address.
  access_config.[N].backup_info.[N].address_custom
    string    Tenant-defined backup access address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_config": [
    {
      "backup_info": [
        {
          "address": "string",
          "address_custom": "string",
          "priority": 255
        }
      ],
      "backup_mode": "string",
      "site_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
