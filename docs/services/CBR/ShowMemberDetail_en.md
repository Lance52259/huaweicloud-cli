# ShowMemberDetail

This API is used to obtain the details of a backup share member.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/backups/{{backup_id}}/members/{{member_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID
  --member_id
    required    string    path    Member ID, which is the project ID of the tenant who receives the shared backup.
```

## Examples

```bash
hcloud CBR ShowMemberDetail --cli-profile=profileName --project_id=value --backup_id=value --member_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
