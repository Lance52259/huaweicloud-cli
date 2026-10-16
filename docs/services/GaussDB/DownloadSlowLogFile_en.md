# DownloadSlowLogFile

This API is used to obtain links for downloading slow query logs.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/{{node_id}}/slowlog-download`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --node_id
    required    string    path    Node ID.
```

## Examples

```bash
hcloud GaussDB DownloadSlowLogFile --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  list.[N].job_id
    string    Task ID.
  list.[N].file_name
    string    File name.
  list.[N].status
    string    Status.
    
    Value:
    - **SUCCESS**: The download link has been generated.
    - **EXPORTING**: The download link is being generated.
    - **FAILED**: The download link failed to be generated.
  list.[N].file_size
    string    File size, in KB.
  list.[N].file_link
    string    Download link. The link is valid for 5 minutes.
  list.[N].create_at
    integer    Creation time.
  list.[N].updated_at
    integer    Update time.
  count
    integer    Number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "list": [
    {
      "create_at": 1723795967769,
      "file_link": "https://obs.cn-southwest-244.ulanqab.huawei.com:443/dbsbucket-0-cn-southwest-244-ea3ffcbdb5cc4b5789a77884f9******/62b83dfd385f4d96afa6c7afd36dad7b_gaussdbformysql_slowlog_download_20240816081247776?AWSAccessKeyId=********************\u0026Expires=1723796280\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=51RXPvQJg2RSolfqCHOqF5********",
      "file_name": "62b83dfd385f4d96afa6c7afd36dad7b_gaussdbformysql_slowlog_download_20240816081247776",
      "file_size": 0,
      "job_id": "73a5f4df-a111-4e09-b543-5ff3863eda71",
      "status": "SUCCESS",
      "updated_at": 1723795980907
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
