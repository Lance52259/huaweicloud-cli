# UpdateAccessProgress

This API is used to return access progress.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/instance/{{instance_id}}/access-progress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --status
    required    integer    body    **Definition**
    Completion information
    **Constraints**
    N/A
    **Range**
    - **0**: unfinished
    - **1**: finished
    - **2**: skipped
    **Default Value**
    N/A
  --step
    required    integer    body    **Definition**
    How to Develop
    **Constraints**
    N/A
    **Range**
    - **1**: Add the back-to-source IP addresses to the whitelist.
    - **2**: Test connectivity.
    - **3**: Modify DNS resolution.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF UpdateAccessProgress --cli-profile=profileName --project_id=value --instance_id=value --status=1 --step=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  step
    integer    **Definition**
    How to Develop
    **Constraints**
    N/A
    **Range**
    - **1**: Add the back-to-source IP addresses to the whitelist.
    - **2**: Test connectivity.
    - **3**: Modify DNS resolution.
    **Default Value**
    N/A
  status
    integer    **Definition**
    Completion information
    **Constraints**
    N/A
    **Range**
    - **0**: unfinished
    - **1**: finished
    - **2**: skipped
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": 0,
  "step": 1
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
