# ShowErrorLogDownloadLink

This API is used to download error logs.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/{{node_id}}/errorlog-download`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowErrorLogDownloadLink --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    
    Quantity.
    
    **Range**
    
    N/A
  list.[N].job_id
    string    **Definition**
    
    Task ID.
    
    **Range**
    
    N/A
  list.[N].file_name
    string    **Definition**
    
    File name.
    
    **Range**
    
    N/A
  list.[N].status
    string    **Definition**
    
    Status.
    
    **Range**
    
    N/A
  list.[N].file_size
    string    **Definition**
    
    File size.
    
    **Range**
    
    N/A
  list.[N].file_link
    string    **Definition**
    
    File download link.
    
    **Range**
    
    N/A
  list.[N].create_at
    integer    **Definition**
    
    Creation time.
    
    **Range**
    
    N/A
  list.[N].updated_at
    integer    **Definition**
    
    Update time.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "list": {
    "create_at": "1756813099162,",
    "file_link": "https://dbs-8-cn-southwest-244-daa9b64ec3384882a3309ffee81-taurusbackup.obs.cn-southwest-244.ulanqab.huawei.com:443/bf8980ee81094baeb4a22193e6a23bcb_taurusdb_errorlog_download_20250902113819162?AWSAccessKeyId=EOCHIO6KJTEGELBPOMOJ\u0026Expires=1756813414\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=YOLQZ4lesVp5Ak71YPYcsD87yW0%3D",
    "file_name": "bf8980ee81094baeb4a22193e6a23bcb_taurusdb_errorlog_download_20250902113819162",
    "file_size": "3",
    "job_id": "62c263e1-b8dc-4f3c-a76c-3175d13d5003",
    "status": "SUCCESS",
    "updated_at": 1756813109903
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
