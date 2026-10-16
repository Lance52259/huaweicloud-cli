# ListVulHostBackups

This API is used to query the list of backups available for rollback.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/backup/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    query    **Definition**
    Host ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. Run `hcloud HSS ListVulHostBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHostBackups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulHostBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].backup_time
    integer    **Definition**
    Backup time (timestamp, in milliseconds).
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].backup_id
    string    **Definition**
    Backup ID.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].backup_name
    string    **Definition**
    Backup name.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].status
    string    **Definition**
    Backup status
    **Range**
    - **available**: available
    - **protecting**: backup in progress
    - **deleting**: deleting
    - **restoring**: restoring
    - **error**: error
    - **waiting_protect**: to be backed up
    - **waiting_delete**: to be deleted
    - **waiting_restore**: to be restored
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "backup_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "backup_name": "hss_fix_vul_backup",
      "backup_time": 11,
      "status": "available"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
