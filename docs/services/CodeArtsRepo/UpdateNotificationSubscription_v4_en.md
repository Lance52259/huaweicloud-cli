# UpdateNotificationSubscription

This API is used to modify repository notification settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/notification-subscriptions/subscription`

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
  --type
    required    string    query    **Definition**
    Notification type.
    **Range**
      - internal_message: indicates intra-site messages.
      - email: indicates emails.
      - qyweixin: indicates WeCom.
      - feishu: indicates Feishu.
     - dingding: indicates DingTalk.
  --config_source
    optional    string    body    **Definition**
    Configuration source.
  --enabled
    optional    boolean    body    **Definition**
    Enable notifications.
  --subscript_events.[N].action
    optional    string    body    **Definition**
    Event name.
    - create: indicates creation.
    - open: indicates open.
    - update: indicates update.
    - delete: indicates deletion.
    - merge: indicates merge.
    - review: indicates review.
    - approve: indicates approving.
    - create_note: indicates comment creation.
    - resolve_note: indicates comment resolution.
    - mention: indicates being mentioned.
  --subscript_events.[N].enabled
    optional    boolean    body    **Definition**
    Enable event notification.
  --subscript_events.[N].resource_type
    optional    string    body    **Definition**
    Resource type.
    - repo: repository.
    - mr: merge request (MR).
    - member: member.
    - note: review comment.
  --subscript_events.[N].role_ids.[N]
    optional    array<string>    body    **Definition**
    ID list of roles to be notified.
  --subscript_events.[N].role_names.[N]
    optional    array<string>    body    **Definition**
    List of roles to be notified.
    - creator: indicates creator.
    - assignee: indicates merger.
    - reviewer: indicates scorer.
    - scorer: indicates approver.
    - approver: indicates reviewer.
  --waring_repo_usage_rate
    optional    integer    body    **Definition**
    Repository usage alarm threshold (%).
  --webhook_config.mention_phone
    optional    string    body    **Definition**
    Mobile phone number list (Base64 encoding required). Tag a member: Mention the member corresponding to the mobile phone number in the group with max. 1,000 characters and max. 30 characters for each mention. Mentions should be separated by semicolons (;).
  --webhook_config.mention_users
    optional    string    body    **Definition**
    User ID list. Tag a member: Mention a specified member in the group with max. 1,000 characters and max. 100 characters for each mention. Mentions should be separated by semicolons (;).
  --webhook_config.token
    optional    string    body    **Definition**:
    Key
  --webhook_config.url
    optional    string    body    **Definition**
    URL of the webhook (Base64 encoding is required).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config_source": "repo",
    "enabled": true,
    "subscript_events": [
      {
        "action": "create",
        "enabled": true,
        "resource_type": "repo",
        "role_ids": [
          {}
        ],
        "role_names": [
          {}
        ]
      }
    ],
    "waring_repo_usage_rate": 60,
    "webhook_config": {
      "mention_phone": "string",
      "mention_users": "string",
      "token": "string",
      "url": "string"
    }
  },
  "path": {
    "repository_id": 1
  },
  "query": {
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  repository_id
    integer    **Definition**
    Repository ID.
  enabled
    boolean    **Definition**
    Enable notifications.
  config_source
    string    **Definition**
    Configuration source.
  webhook_config.url
    string    **Definition**
    Webhook URL.
  webhook_config.mention_users
    string    **Definition**
    User ID list. Tag a member: Mention a specified member in the group with max. 1,000 characters and max. 100 characters for each mention. Mentions should be separated by semicolons (;).
  webhook_config.mention_phone
    string    **Definition**
    Mobile phone number list. Tag a member: Mention the member corresponding to the mobile phone number in the group with max. 1,000 characters and max. 30 characters for each mention. Mentions should be separated by semicolons (;).
  webhook_config.has_token
    boolean    **Definition**
    Whether a token is set.
  waring_repo_usage_rate
    integer    **Definition**
    Repository usage alarm threshold (%).
  subscript_events.[N].resource_type
    string    **Definition**
    Resource type.
    - repo: repository.
    - mr: merge request (MR).
    - member: member.
    - note: review comment.
  subscript_events.[N].action
    string    **Definition**
    Event name.
    - create: indicates creation.
    - open: indicates open.
    - update: indicates update.
    - delete: indicates deletion.
    - merge: indicates merge.
    - review: indicates review.
    - approve: indicates approving.
    - create_note: indicates comment creation.
    - resolve_note: indicates comment resolution.
    - mention: indicates being mentioned.
  subscript_events.[N].enabled
    boolean    **Definition**
    Enable event notification.
  subscript_events.[N].role_ids.[N]
    array<string>    **Definition**
    ID list of roles to be notified.
  subscript_events.[N].role_names.[N]
    array<string>    **Definition**
    List of roles to be notified.
    - creator: indicates creator.
    - assignee: indicates merger.
    - reviewer: indicates scorer.
    - scorer: indicates approver.
    - approver: indicates reviewer.
```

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
    "url": "https://example.com/cgi-bin/webhook/send?key=xxxx"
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
