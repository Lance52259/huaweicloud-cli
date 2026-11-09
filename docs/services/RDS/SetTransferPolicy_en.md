# SetTransferPolicy

Configuring an Automatic Transfer Policy

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/transfer/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --policy.[N].backup_type
    optional    string    body    Type of backups to be transferred
    snapshot:manual backup
    db:automated backup
    log:incremental backup
  --policy.[N].destination
    optional    string    body    Destination bucket
  --policy.[N].period
    optional    string    body    Automatic transfer period
  --policy.[N].prefix
    optional    string    body    Prefix of the storage location in the destination OBS bucket
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetTransferPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetTransferPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy": [
      {
        "backup_type": "value",
        "destination": "value",
        "period": "\"* * 1,2,3,4,5,6,7\"",
        "prefix": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SetTransferPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
