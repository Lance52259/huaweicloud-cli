# UpdateAccessAddressBackupConfig

Modifies the backup configuration of a Workspace access address.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/access-config/address-backup`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAccessAddressBackupConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessAddressBackupConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_config": [
      {
        "backup_info": [
          {
            "address": "string",
            "address_custom": "string",
            "priority": 0
          }
        ],
        "backup_mode": "ON",
        "site_id": "string"
      }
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
hcloud Workspace UpdateAccessAddressBackupConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
