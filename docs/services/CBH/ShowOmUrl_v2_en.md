# ShowOmUrl

This API is used to obtain an O&M URL.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/get-om-url`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_account_name
    required    string    query    Account that the managed server belongs to.
  --ip_address
    required    string    query    IP address of the server managed by the CBH instance.
  --server_id
    required    string    query    ID of the server where the CBH instance is deployed.
```

## Examples

```bash
hcloud CBH ShowOmUrl/v2 --cli-profile=profileName --project_id=value --host_account_name=value --ip_address=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  state
    string    Status of the task for obtaining an O&M URL.
     #SUCCESS(0): The URL has been obtained. If the status is not SUCCESS, the task failed. Locate the cause by referring to the following error codes and the corresponding descriptions.
     # IAM_USER_CONFLICT(1016): There were IAM user conflicts.
     # HOST_NOT_MANAGE(1): The server requested has not be managed by CBH.
     # HOST_ACCOUNT_NOT_EXIST(553): The account for logging in to the server is unavailable.
     # IAM_USER_NO_PERMISSION(901): IAM user does not have the permission to maintain the server.
     # CUR_VERSION_NOT_SUPPORT_OPERATION(9001): The current service version does not support the task.
     # INS_WHITE_LIST_INITIALIZING(9002): The instance trustlist is being initialized. Please try again later.
     # UNKNOWN_ERROR(9003): Unknown error
  description
    string    Message displayed when the task for obtaining an URL fails.
  login_url
    string    ECS O&M login address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "login_url": "xxxxxx",
  "state": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
