# UpdateMemberStatus

This API is used to update the status of a backup share member.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/backups/{{backup_id}}/members/{{member_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID
  --member_id
    required    string    path    Member ID
  --status
    required    string    body    Status of a shared backup
  --vault_id
    optional    string    body    Specifies the vault in which the shared backup is to be stored. Only UUID is supported.
     When updating the status of a backup share member status, if the backup is accepted, **vault_id** must be specified. If the backup is rejected, **vault_id** is not required.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR UpdateMemberStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR UpdateMemberStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": "accepted",
    "vault_id": "string"
  },
  "path": {
    "backup_id": "value",
    "member_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR UpdateMemberStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  member.status
    string    Backup sharing status
  member.created_at
    string    Backup sharing time, for example, **2020-02-05T10:38:34.209782**
  member.updated_at
    string    Update time, for example, **2020-02-05T10:38:34.209782**
  member.backup_id
    string    Backup ID
  member.image_id
    string    ID of the image created by using the accepted shared backup
  member.dest_project_id
    string    ID of the project with which the backup is shared
  member.vault_id
    string    ID of the vault where the shared backup is stored
  member.id
    string    ID of the shared record
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "member": {
    "backup_id": "17c9acd8-3af3-4401-bab9-ff1cfac15561",
    "created_at": "2020-02-24T09:36:00.479033",
    "dest_project_id": "0761021b8900d2622f38c0115db0b331",
    "id": "824a90b3-c562-448b-ab04-60ea4a97cf60",
    "image_id": null,
    "status": "accepted",
    "updated_at": null,
    "vault_id": "4b27c05b-8ad7-48c6-a886-526666c035f0"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
