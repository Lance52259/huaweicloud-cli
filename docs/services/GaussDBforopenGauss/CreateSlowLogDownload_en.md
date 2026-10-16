# CreateSlowLogDownload

This API is used to create a slow query log download task.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/download`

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
hcloud GaussDBforopenGauss CreateSlowLogDownload --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  list.[N].id
    string    **Definition**:
    Slow query log ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].node_id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].workflow_id
    string    **Definition**:
    Workflow ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].file_name
    string    **Definition**:
    File name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].file_size
    string    **Definition**:
    File size in bytes.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].file_link
    string    **Definition**:
    Link for downloading the file.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].bucket_name
    string    **Definition**:
    Bucket name
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].created_at
    integer    **Definition**:
    Creation time, in millisecond timestamp format.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].updated_at
    integer    **Definition**:
    Update time, in millisecond timestamp format.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].version
    string    **Definition**:
    Slow query log version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  list.[N].status
    string    **Definition**:
    Slow query log download status.
    **Constraints**:
    N/A
    **Range**:
    EXPORTING: preparing  SUCCESS: preparation completed
    **Default Value**:
    N/A
  list.[N].message
    string    **Definition**:
    Slow query log message.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "list": [
    {
      "bucket_name": null,
      "created_at": 1692758611782,
      "file_link": "***",
      "file_name": "c7025305deb34ae9af1be94f698e7949_slowlog_download__9d8c79cc41074452977a564b335220f5no1420230823024331782",
      "file_size": "719.0",
      "id": "64d7bad3-6665-4590-baa2-eb5394e49625",
      "instance_id": "9b2f4cc6cd584c67bc179a2bfbb37f90in14",
      "message": null,
      "node_id": "9d8c79cc41074452977a564b335220f5no14",
      "status": "EXPORTING",
      "updated_at": 1692758611782,
      "version": null,
      "workflow_id": "7d77153c12dde-4f3c-a333-7d30503267f2"
    },
    {
      "bucket_name": null,
      "created_at": 1692758611727,
      "file_link": "***",
      "file_name": "c7025305deb34ae9af1be94f698e7949_slowlog_download__9d03b0a73ebd415eb2f692862f326cb7no1420230823024331727",
      "file_size": "719.0",
      "id": "4712c3b1-d26a-49d4-9652-211d6ac106c5",
      "instance_id": "9b2f4cc6cd584c67bc179a2bfbb37f90in14",
      "message": null,
      "node_id": "9d03b0a73ebd415eb2f692862f326cb7no14",
      "status": "EXPORTING",
      "updated_at": 1692758611727,
      "version": null,
      "workflow_id": "7d77153c12dde-4805-bd0b-d70c803a873a"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
