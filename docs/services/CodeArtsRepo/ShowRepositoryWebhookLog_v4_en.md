# ShowRepositoryWebhookLog

Obtaining Details About Specified Logs of Specified Webhooks in Repositories

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/hooks/{{hook_id}}/logs/{{log_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --hook_id
    required    integer    path    **Definition**
    Webhook ID.
  --log_id
    required    integer    path    **Definition:**
    Webhook log ID.
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryWebhookLog/v4 --cli-profile=profileName --hook_id=1 --log_id=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition:**
    Webhook log ID.
  web_hook_id
    integer    **Definition:**
    Webhook ID.
  trigger
    string    **Definition:**
    Trigger type.
  url
    string    **Definition:**
    Request address.
  response_status
    string    **Definition:**
    Response status. The default value is the response code. If the Webhook address does not return a response or other exceptions occur, internal error is recorded.
  execution_duration
    number    **Definition:**
    Response duration, in seconds.
  uuid
    string    **Definition:**
    Each time the Webhook sends a message, the request body contains the **uuid** field. The value here is the **uuid** field of the record.
  created_at
    string    **Definition:**
    Creation time.
  updated_at
    string    **Definition:**
    Update time.
  request_headers
    object    **Definition:**
    Request header. Sensitive information, such as the transferred token, will be hidden here.
  request_data
    object    **Definition:**
    Request body. The email address will be hidden here.
  response_headers
    object    **Definition:**
    Response header.
  response_body
    object    **Definition:**
    Response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2025-05-23T14:54:37.78+08:00",
  "execution_duration": 0.01,
  "id": 664135687,
  "request_data": {
    "object_kind": "push"
  },
  "request_headers": {
    "Content-Type": "application/json"
  },
  "response_body": "{\"result\": \"success\"}",
  "response_headers": {
    "Content-Length": 0
  },
  "response_status": "200",
  "trigger": "push_hooks",
  "updated_at": "2025-05-23T14:54:37.78+08:00",
  "url": "http://demo.com",
  "uuid": "161f36e5-fe6c-428d-9c17-1ce833f810e6",
  "web_hook_id": 990085
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
