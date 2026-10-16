# ConfirmAsyncJob

This API is used to query the execution details of an asynchronous task.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/async-job/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    **Definition**
    ID of the asynchronous task.
    **Constraints**
    N/A
    **Range**
    The value contains 32 characters. Only letters and digits are supported.
    **Default Value**
    N/A
  --enterpriseProjectId
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
```

## Examples

```bash
hcloud WAF ConfirmAsyncJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the asynchronous task, for example, **RUNNING**, **SUCCESS**, or **FAILED**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  message
    string    **Definition**
    Description of the asynchronous task, which indicates the progress or result of the current task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  job_id
    string    **Definition**
    ID of an asynchronous task, which uniquely identifies the task progress or result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f67a449d22634193a7edd4edb5b29ee5",
  "message": "Checking domain name configuration",
  "status": "RUNNING"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
