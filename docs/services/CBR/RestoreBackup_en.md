# RestoreBackup

This API is used to restore backup data.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/backups/{{backup_id}}/restore`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID
  --restore.details.destination_path
    optional    string    body    目的路径
  --restore.mappings.[N].backup_id
    optional    string    body    Disk backup ID
  --restore.mappings.[N].volume_id
    optional    string    body    ID of the disk to which data is restored
  --restore.power_on
    optional    boolean    body    Whether the server is powered on after restoration. By default it is powered on after restoration.
  --restore.resource_id
    optional    string    body    ID of the resource to be restored
  --restore.server_id
    optional    string    body    ID of the target VM to be restored. This parameter is mandatory for VM restoration.
  --restore.volume_id
    optional    string    body    ID of the target disk to be restored. This parameter is mandatory for disk restoration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR RestoreBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR RestoreBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "restore": {
      "details": {
        "destination_path": "string"
      },
      "mappings": [
        {
          "backup_id": "string",
          "volume_id": "string"
        }
      ],
      "power_on": true,
      "resource_id": "string",
      "server_id": "string",
      "volume_id": "string"
    }
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR RestoreBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
