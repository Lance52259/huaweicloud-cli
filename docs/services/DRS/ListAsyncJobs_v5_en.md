# ListAsyncJobs

This API is used to query the list of tasks asynchronously created in batches.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/batch-async-jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --async_job_id
    optional    string    query    ID of tasks asynchronously created in batches.
  --domain_name
    optional    string    query    Tenant name of tasks asynchronously created in batches.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
  --sort_dir
    optional    string    query    Result sorting order. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **desc**.
  --sort_key
    optional    string    query    The keyword based on which the returned results are sorted. The default value is **create_time**.
  --status
    optional    string    query    Status of tasks asynchronously created in batches.
  --user_name
    optional    string    query    Username of tasks asynchronously created in batches.
```

## Examples

1. Run `hcloud DRS ListAsyncJobs/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListAsyncJobs/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "async_job_id": "value",
    "domain_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud DRS ListAsyncJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of items in the list, which is irrelevant to pagination.
  jobs.[N].async_job_id
    string    ID of tasks asynchronously created in batches.
  jobs.[N].status
    string    Status of tasks asynchronously created in batches. The value can be:
    - ASYNC_JOB_VALIDATING: Parameters of tasks asynchronously created in batches are being verified.
    - ASYNC_JOB_VALIDATE_FAILED: Parameters of tasks asynchronously created in batches fail to be verified.
    - AUTO_PARAM_VALIDATE_SUCCESS: Parameters of tasks asynchronously created in batches are verified successfully.
    - COMMIT_SUCCESS: Tasks asynchronously created in batches are successfully submitted.
  jobs.[N].domain_name
    string    Tenant name of tasks asynchronously created in batches.
  jobs.[N].user_name
    string    Username of tasks asynchronously created in batches.
  jobs.[N].create_time
    string    Time when tasks are asynchronously created in batches.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "async_job_id": "bd4193aa-072d-4ce6-beec-adffc7252341",
      "create_time": "2022-11-07T06:41:08Z",
      "domain_name": "domain_name1",
      "status": "ASYNC_JOB_CREATING",
      "user_name": "user_name1"
    },
    {
      "async_job_id": "7b65d750-51e5-4647-a088-663d28152a3d",
      "create_time": "2022-11-05T16:03:45Z",
      "domain_name": "domain_name2",
      "status": "ASYNC_JOB_COMPLETED",
      "user_name": "user_name2"
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
