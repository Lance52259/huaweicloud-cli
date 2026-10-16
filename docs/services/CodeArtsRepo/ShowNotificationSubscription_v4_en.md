# ShowNotificationSubscription

This API is used to obtain repository notification settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/notification-subscriptions/subscription`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Notification type.
    **Range**
      - internal_message: indicates intra-site messages.
      - email: indicates emails.
      - qyweixin: indicates WeCom.
      - feishu: indicates Feishu.
     - dingding: indicates DingTalk.
```

## Examples

```bash
hcloud CodeArtsRepo ShowNotificationSubscription/v4 --cli-profile=profileName --repository_id=1 --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_source": "repo",
  "enabled": true,
  "repository_id": 2111978605,
  "subscript_events": [
    {
      "action": "open",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "update",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "merge",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "review",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "approve",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "create_note",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "resolve_note",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "delete",
      "enabled": true,
      "resource_type": "repo",
      "role_ids": [
        ""
      ],
      "role_names": null
    },
    {
      "action": "capacity_warning",
      "enabled": true,
      "resource_type": "repo",
      "role_ids": [
        ""
      ],
      "role_names": null
    }
  ],
  "waring_repo_usage_rate": 60,
  "webhook_config": {
    "mention_phone": "17812341234;18512341234;16712345678",
    "mention_users": "1;2",
    "url": "https://example.com/webhook/send?key=xxxx"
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
