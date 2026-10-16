# AuthorizeBackupDownload

This API is used to authorize users to download instance-level and table-level full and differential backups using OBS Browser+. Only backups stored in OBS can be downloaded.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups/{{backup_id}}/download/authorization`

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
  --backup_id
    required    string    path    **Definition**:
    Backup ID, which uniquely identifies a backup. You can obtain the backup ID by calling [Querying Backups](#EN-US_TOPIC_0000002014026389).
    **Constraints**:
    N/A
    **Range**:
    The value must be in UUID format, exactly 36 characters long, and contain only letters and digits.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss AuthorizeBackupDownload --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bucket
    string    **Definition**:
    Name of the bucket where the file is stored.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  file_paths.[N]
    array<string>    **Definition**:
    Paths from which backups can be downloaded using OBS Browser+.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket": "dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980",
  "file_paths": [
    "078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/1703233711888"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
