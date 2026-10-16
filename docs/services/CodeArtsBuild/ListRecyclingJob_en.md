# ListRecyclingJob

Querying the Build Tasks in the Recycle Bin

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/recycling-jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page_no
    optional    integer    query    Page number, indicating that the query starts from this page. The value of page_no is no less than 1.
  --page_size
    optional    integer    query    Number of items displayed on each page. The value of page_size is no more than 100.
  --search
    optional    string    query    The task name as the search query.
```

## Examples

```bash
hcloud CodeArtsBuild ListRecyclingJob --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Status.
  message
    string    Message.
  err_code
    string    Error code.
  result.keep_time
    integer    Task retention period.
  result.total
    integer    Total number of items.
  result.job_list.[N].job_id
    string    Task ID.
  result.job_list.[N].job_name
    string    Task name.
  result.job_list.[N].project_id
    string    CodeArts project ID.
  result.job_list.[N].creator_name
    string    Creator.
  result.job_list.[N].creator_id
    string    Creator ID.
  result.job_list.[N].create_time
    string    Creation time.
  result.job_list.[N].delete_time
    string    Deletion time.
  result.job_list.[N].create_time_stamp
    string    Creation timestamp.
  result.job_list.[N].delete_time_stamp
    string    Deletion timestamp.
  status
    string    Status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_list": [
      {
        "create_time": "2024-09-20 14:38:49",
        "create_time_stamp": "1726814329",
        "creator_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "creator_name": "testUser",
        "delete_time": "2024-09-23 17:40:55",
        "delete_time_stamp": "1727084455",
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "job_name": "testJobName",
        "project_id": "b4d3971c3988463b865f6f920846149e",
        "project_name": null,
        "region": null
      }
    ],
    "keep_time": 29,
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
