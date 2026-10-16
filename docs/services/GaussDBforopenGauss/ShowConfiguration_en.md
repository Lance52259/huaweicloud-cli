# ShowConfiguration

This API is used to query extended backup policies.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowConfiguration --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rate_limit
    integer    **Definition**:
    Backup flow control, in MB/s.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  prefetch_block
    integer    **Definition**:
    Number of differential prefetch pages.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  file_split_size
    integer    **Definition**:
    Shard size, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  enable_standby_backup
    boolean    **Definition**:
    Whether to enable standby node backup.
    **Constraints**:
    N/A
    **Range**:
    true: This function is enabled.  false: This function is disabled.
    **Default Value**:
    N/A
  close_compression
    boolean    **Definition**:
    Whether to disable backup compression.
    **Constraints**:
    N/A
    **Range**:
    true: This function is disabled.  false: This function is enabled.
    **Default Value**:
    N/A
  default_backup_media_type
    string    **Definition**:
    Default backup storage medium.
    **Constraints**:
    N/A
    **Range**:
    OBS
    **Default Value**:
    N/A
  default_backup_method
    string    **Definition**:
    Default backup method.
    **Constraints**:
    N/A
    **Range**:
    PHYSICAL_BACKUP: physical backup  EBACKUP: snapshot backup
    **Default Value**:
    N/A
  backup_parallel_degree
    integer    **Definition**:
    Number of concurrent backup tasks. A backup task is split into multiple subtasks to improve backup efficiency.
    **Constraints**:
    N/A
    **Range**:
    1, 2, 4, or 8
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_backup_media": "OBS",
  "default_backup_method": "PHYSICAL_BACKUP",
  "enable_compression": false,
  "enable_standby_backup": false,
  "filesplit_size": 4,
  "prefetch_block": 65,
  "rate_limit": 76
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
