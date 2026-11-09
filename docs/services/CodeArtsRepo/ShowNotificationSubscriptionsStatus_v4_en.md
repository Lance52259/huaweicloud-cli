# ShowNotificationSubscriptionsStatus

This API is used to obtain the status of repository notification settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/notification-subscriptions/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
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
hcloud CodeArtsRepo ShowNotificationSubscriptionsStatus/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  internal_message.config_source
    string    **Definition**
    Configuration source.
  internal_message.enabled
    boolean    **Definition**
    Enable notifications.
  email.config_source
    string    **Definition**
    Configuration source.
  email.enabled
    boolean    **Definition**
    Enable notifications.
  qyweixin.config_source
    string    **Definition**
    Configuration source.
  qyweixin.enabled
    boolean    **Definition**
    Enable notifications.
  feishu.config_source
    string    **Definition**
    Configuration source.
  feishu.enabled
    boolean    **Definition**
    Enable notifications.
  dingding.config_source
    string    **Definition**
    Configuration source.
  dingding.enabled
    boolean    **Definition**
    Enable notifications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dingding": {
    "config_source": "repo",
    "enabled": false
  },
  "email": {
    "config_source": "repo",
    "enabled": true
  },
  "feishu": {
    "config_source": "repo",
    "enabled": false
  },
  "internal_message": {
    "config_source": "repo",
    "enabled": false
  },
  "qyweixin": {
    "config_source": "repo",
    "enabled": false
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
