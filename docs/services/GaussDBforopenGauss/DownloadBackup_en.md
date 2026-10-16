# DownloadBackup

This API is used to obtain the backup download link.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backup-files`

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
    required    string    query    **Definition**:
    Backup ID, which uniquely identifies an instance backup and is used to query information about a backup. When you call this API for the first time and only specify the mandatory parameter project_id, you can obtain the value of backup_id from the response parameters.
    **Constraints**:
    N/A
    **Range**:
    The value is compliant with the UUID format and can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss DownloadBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  files.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  files.[N].size
    integer    **Definition**:
    Storage space, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  files.[N].download_link
    string    **Definition**:
    Download address of the SSL certificate.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  files.[N].link_expired_time
    string    **Definition**:
    Link expiration time. The format is yyyy-mm-ddThh:mm:ssZ. T indicates the start of a time. Z indicates the time zone offset, for example, the offset in the Beijing time zone is +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  bucket
    string    **Definition**:
    Name of the bucket where the file is stored.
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
  "files": [
    {
      "download_link": "https://{endpoint}/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/roach/20210923_194842/roach_master_updated.metadata?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1651044438\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=%2FLvgkkV6cmTUo897wPGb35lYASo%3D",
      "link_expired_time": "2018-08-06T12:41:14+0800",
      "name": "078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/roach/20210923_194842/roach_master_updated.metadata",
      "size": 2803
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
