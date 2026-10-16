# ShowLastHistory

Queries the latest successful build history of a specified code repository.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{project_id}}/last-history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repository_name
    required    string    query    Name of the code repository. Chinese characters are not supported.
```

## Examples

```bash
hcloud CodeArtsBuild ShowLastHistory --cli-profile=profileName --project_id=value --repository_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  record_id
    string    ID of a build record,which is unique key
  job_id
    string    build task ID
  job_name
    string    build task Name
  build_number
    integer    Build Number
  start_time
    string    Build Start Time.
  end_time
    string    Build End Time.
  result
    string    Build the execution result.
  commit_id
    string    commitId
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_number": 16,
  "commit_id": "e311c54476e0e536f0ecdeeba8dc184216fa2057",
  "end_time": "2021-07-22T16:27:15+08:00",
  "job_id": "37be03edd1da430c8079504d546cc499",
  "job_name": "Test Task 01",
  "record_id": "20210722.16",
  "result": "SUCCESS",
  "start_time": "2021-07-22T16:26:52+08:00"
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
