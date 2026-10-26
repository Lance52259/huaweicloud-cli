# AddMember

This API is used to add a member with whom the backup can be shared. Only cloud server backups can be shared among tenants in the same region.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/backups/{{backup_id}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID
  --domains.[N]
    optional    array<string>    body    Domain IDs of the backup share members to be added.
  --members.[N]
    optional    array<string>    body    Project IDs of the backup share members to be added
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR AddMember --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR AddMember --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domains": [
      {}
    ],
    "members": [
      {}
    ]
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
hcloud CBR AddMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  members.[N].status
    string    Backup sharing status
  members.[N].created_at
    string    Backup sharing time, for example, **2020-02-05T10:38:34.209782**
  members.[N].updated_at
    string    Update time, for example, **2020-02-05T10:38:34.209782**
  members.[N].backup_id
    string    Backup ID
  members.[N].image_id
    string    ID of the image created by using the accepted shared backup
  members.[N].dest_project_id
    string    ID of the project with which the backup is shared
  members.[N].vault_id
    string    ID of the vault where the shared backup is stored
  members.[N].id
    string    ID of the shared record
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "backup_id": "0b07081e-3ec7-4e77-8571-54e2947da422",
      "created_at": "2020-02-05T10:38:34.209782",
      "dest_project_id": "075e6035d300d48c2fd0c00b78b71ebf",
      "id": "3c5a3015-c3a0-4dc6-a1e2-917b90f62319",
      "image_id": null,
      "status": "pending",
      "updated_at": null,
      "vault_id": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
