# ListGroupWebhooks

This API is used to obtain the Webhook list of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/hooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListGroupWebhooks/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2024-10-15T22:30:24+08:00",
    "description": "Code check.",
    "event_cfgs": [
      {
        "cfgs": {
          "compare_type": null,
          "pattern": ""
        },
        "event_type": "cr-comment-added"
      }
    ],
    "id": 1,
    "merge_requests_events": false,
    "name": "Code check.",
    "note_events": false,
    "project_cfgs": [
      {
        "branch": "",
        "branch_type": null,
        "project": "",
        "project_type": 0
      }
    ],
    "push_events": true,
    "push_events_branch_regex_filter": ".*",
    "tag_push_events": true,
    "token": "",
    "token_type": "X-Repo-Token",
    "updated_at": "2024-10-15T22:30:24+08:00",
    "url": "https://demo.com"
  },
  {
    "created_at": "2024-10-15T22:30:24+08:00",
    "description": "Code check.",
    "event_cfgs": [
      {
        "cfgs": {
          "compare_type": null,
          "pattern": ""
        },
        "event_type": "cr-comment-added"
      }
    ],
    "id": 2,
    "merge_requests_events": false,
    "name": "Code check.",
    "note_events": false,
    "project_cfgs": [
      {
        "branch": "",
        "branch_type": null,
        "project": "",
        "project_type": 0
      }
    ],
    "push_events": true,
    "push_events_branch_regex_filter": ".*",
    "tag_push_events": true,
    "token": "************",
    "token_type": "X-Repo-Token",
    "updated_at": "2024-10-15T22:30:24+08:00",
    "url": "https://demo1.com"
  }
]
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
