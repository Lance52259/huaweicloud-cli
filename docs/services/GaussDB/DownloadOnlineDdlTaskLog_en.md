# DownloadOnlineDdlTaskLog

This API is used to obtain the download link of the log records of a lock-free change task.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/online-ddl-task/log/download`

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
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --task_id
    required    string    body    **Definition**
    
    ID of a lock-free change task.
    To obtain this value, see [Querying Lock-Free Change Task Records](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListOnlineDdlTaskRecords.html).
    
    **Constraints**
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDB DownloadOnlineDdlTaskLog --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  download_link
    string    **Definition**
    
    Link for downloading the logs of a lock-free change task.
    
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_link": "https://dbsbucket-0-cn-southwest-244-62abce8e673345ee86a883bffa39e22b.obs.cn-southwest-244.ulanqab.huawei.com:443/d02d68415fbe4d0c83cf3f205dbea01d_e635bd7a43244fb796c16f8de778f3e4in01_41f50f0f-5b7a-4d29-8a58-ad16c8592874.tar.gz?AWSAccessKeyId=F9HIDDGYSUHENTAHG82W\u0026Expires=1775725731\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=qlAziDztYkIyX88nt9DCNc0TQHU%3D"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
