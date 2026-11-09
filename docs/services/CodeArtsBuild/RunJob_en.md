# RunJob

Run the build task command to transfer user-defined parameters.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/jobs/build`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild RunJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild RunJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_id": "f5af662119404ad187437cd272b5099b",
    "parameter": [
      {
        "name": "codeBranch",
        "value": "master"
      }
    ],
    "scm": {
      "build_commit_id": "f5af662119404ad187437cd272b5099b",
      "build_tag": "build_tag_test"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
