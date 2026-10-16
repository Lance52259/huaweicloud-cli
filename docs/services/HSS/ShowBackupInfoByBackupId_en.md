# ShowBackupInfoByBackupId

This API is used to query a specific backup.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/backup/{{backup_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --backup_id
    required    string    path    **Definition**
    Backup ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowBackupInfoByBackupId --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Backup ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  name
    string    **Definition**
    Backup name.
    **Range**
    The value can contain 0 to 65,535 characters.
  image_type
    string    **Definition**
    Backup type.
    **Range**
    The value can contain 0 to 65,535 characters.
  vault_id
    string    **Definition**
    ID of the vault where the backup resides
    **Range**
    The value can contain 0 to 65,535 characters.
  created_at
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  status
    string    **Definition**
    Backup status.
    **Range**
    The value can contain 0 to 65,535 characters.
  resource_size
    integer    **Definition**
    Resource size.
    **Range**
    The value range is 0 to 2,147,483,647.
  resource_id
    string    **Definition**
    Resource ID, which corresponds to the server ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  resource_type
    string    **Definition**
    Resource type.
    **Range**
    The value can contain 0 to 65,535 characters.
  resource_name
    string    **Definition**
    Resource name, which corresponds to the server name.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].id
    string    **Definition**
    Volume backup ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].name
    string    **Definition**
    Disk backup name.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].image_type
    string    **Definition**
    Backup type.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].vault_id
    string    **Definition**
    ID of the vault where the backup resides
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].status
    string    **Definition**
    Backup status.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].resource_size
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 2,147,483,647.
  children.[N].resource_id
    string    **Definition**
    Resource ID, which corresponds to the server ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].resource_type
    string    **Definition**
    Resource type.
    **Range**
    The value can contain 0 to 65,535 characters.
  children.[N].resource_name
    string    **Definition**
    Resource name, which corresponds to the server name.
    **Range**
    The value can contain 0 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "children": [
    {
      "id": "id_children",
      "name": "dev1"
    }
  ],
  "id": "id",
  "name": "name",
  "resource_id": "resource_id"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
