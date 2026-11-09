# ShowSparkJobUI

Proxy access to running Spark job Spark UI page.
This API is synchronous. Successful call returns Spark UI page content. Depending on the situation, may return HTML pages, JS/CSS resources, JSON data, etc. Only accessible when the job is in running status.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}/spark-ui`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    **Parameter Description**: Spark Job ID, used to uniquely identify the job.
    **Constraints**: N/A.
    **Value Range**: Can only consist of English letters, numbers, underscores and hyphens, with length is 1-64 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowSparkJobUI --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"Content-type\" content=\"text/html; charset=utf-8\"/\u003e\n  ...\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv class=\"container\"\u003eSpark UI Page Content\u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n"
```
### Error response example (HTTP 400)

```json
{
  "spark_job_starting": {
    "value": {
      "error_code": "AIDataLake.01031201",
      "error_msg": "Spark job 019f91ea-966d-7f38-9c61-3d0307b979d1 is starting",
      "solution_msg": "Please wait for the job to running before accessing Spark UI."
    }
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.01031002",
  "error_msg": "Spark job 019f8e9f-fea3-7335-8fd4-f91d6727b141 does not exist",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
