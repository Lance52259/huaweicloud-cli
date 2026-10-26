# ApplyProjectPermission

This API is used to determine if a task uses project-level permissions.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/job/project/permission`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    optional    string    body    **Definition**: 
    Enter the ID of the build task whose history you want to query. To obtain this ID, open the build task details page in your browser, and copy the 32-character string, which includes both digits and letters, at the end of the URL.          **Constraints**: 
    N/A.
    **Range**: 
    The value is 32 characters long. Only letters and digits are allowed.
    **Default Value**: 
    N/A.
  --project_id
    optional    string    body    **Definition**: 
    CodeArts project ID. For details about how to obtain the CodeArts project ID, see [Obtaining a CodeArts Project ID](https://support.huaweicloud.com/api-codeci/cloudbuild_03_0022.html).
    **Constraints**: 
    N/A.
    **Range**: 
    Use a 32-character string containing a mix of digits and letters.
    **Default Value**: 
    N/A.
  --project_switch
    optional    boolean    body    **Definition**: 
    Whether to synchronize the latest project permissions.
    **Constraints**: 
    N/A.
    **Range**: 
    ● true: Use project-level permissions.
    ● false: Do not use project-level permissions.
    **Default Value**: 
    N/A.
```

## Examples

```bash
hcloud CodeArtsBuild ApplyProjectPermission --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result
    string    Result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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
