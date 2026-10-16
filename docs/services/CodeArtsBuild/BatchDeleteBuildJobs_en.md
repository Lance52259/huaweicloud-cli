# BatchDeleteBuildJobs

This API is used to delete build tasks in batches.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `DELETE /v1/job/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_ids.[N]
    required    array<string>    body    JobIdList
```

## Examples

1. Run `hcloud CodeArtsBuild BatchDeleteBuildJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild BatchDeleteBuildJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  }
}
```

```bash
hcloud CodeArtsBuild BatchDeleteBuildJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.job_id
    string    Build task ID.
  result.project_id
    string    ID of the project to which the build task belongs.
  status
    string    Status information.
  error
    string    Returned error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_id": "c798139500d2456d82d95d108f182b5a",
    "project_id": "b4d3971c3988463b865f6f920846149e"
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
