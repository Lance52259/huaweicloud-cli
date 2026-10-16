# RunJob

Run the build task command to transfer user-defined parameters.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/jobs/build`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    body    build task ID; 32-digit string of digits and letters at the end of the browser URL when you edit a build task.
  --parameter.[N].name
    optional    string    body    Parameter Name
  --parameter.[N].value
    optional    string    body    Parameter Value
  --scm.build_commit_id
    optional    string    body    Code commit ID.
  --scm.build_tag
    optional    string    body    Code Tag
```

## Examples

1. Run `hcloud CodeArtsBuild RunJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild RunJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_id": "value",
    "parameter": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "scm": {
      "build_commit_id": "value",
      "build_tag": "value"
    }
  }
}
```

```bash
hcloud CodeArtsBuild RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  octopus_job_name
    string    Temporary Task Name
  actual_build_number
    string    Actual Build Times
  daily_build_number
    string    Build Daily Number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_build_number": "20",
  "daily_build_number": "20200612.20",
  "octopus_job_name": "j_Oaqg..."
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
