# ListUpdateJobHistory

Obtaining the Update Records

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{job_id}}/history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --page_no
    optional    integer    query    Page number, indicating that the query starts from this page. The value of page_no is no less than 1.
  --page_size
    optional    integer    query    Number of items displayed on each page. The value of page_size is no more than 100.
```

## Examples

```bash
hcloud CodeArtsBuild ListUpdateJobHistory --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result.job_update_records.[N].id
    string    Change ID.
  result.job_update_records.[N].update_number
    integer    Update ID.
  result.job_update_records.[N].update_type
    string    Type.
  result.job_update_records.[N].user_id
    string    User ID.
  result.job_update_records.[N].user_name
    string    Username.
  result.job_update_records.[N].nick_name
    string    Nickname.
  result.job_update_records.[N].update_at
    integer    Update time.
  result.total
    integer    Total number of items.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_update_records": [
      {
        "id": "502248950",
        "nick_name": "testUser",
        "update_at": 1726393693000,
        "update_number": 2,
        "update_type": "UPDATE",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "user_name": "testUser"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
