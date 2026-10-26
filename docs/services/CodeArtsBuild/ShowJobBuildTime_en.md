# ShowJobBuildTime

Obtaining the Build Duration Information on the Dashboard

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/report/time`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --interval
    required    integer    query    The query's time range, which can be set to the last few days.
  --job_id
    required    string    query    Build task ID.
    It is a 32-character string that includes digits and letters. It can be found at the end of the browser URL when the build task is edited.
  --repository_name
    required    string    query    Code repository name.
  --branch
    optional    string    query    Code repository branch name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ShowJobBuildTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ShowJobBuildTime --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "branch": "value",
    "interval": 1,
    "job_id": "value",
    "repository_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ShowJobBuildTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.job_id
    string    Task ID.
  result.avg_build_time
    number    Average build duration.
  result.max_build_time
    integer    Duration of the slowest build.
  result.min_build_time
    integer    Duration of the fastest build.
  result.chart.[N].daily_build_number
    string    Daily build ID.
  result.chart.[N].build_number
    integer    Build ID.
  result.chart.[N].build_time
    integer    Duration of each action (s).
  result.chart.[N].build_result
    string    Build result.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "avg_build_time": 0,
    "chart": [
      {
        "build_number": 1,
        "build_result": "SUCCESS",
        "build_time": 20,
        "daily_build_number": "20200612.20"
      }
    ],
    "job_id": "f5af662119404ad187437cd272b5099b",
    "max_build_time": 542477536,
    "min_build_time": 542477536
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
