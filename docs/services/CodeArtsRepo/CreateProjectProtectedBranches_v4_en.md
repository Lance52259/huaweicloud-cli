# CreateProjectProtectedBranches

This API is used to create a protected branch under a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/protected-branches`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Definition**:
    Name of the protected branch
    **Value range**
    1–1,000 characters.
  --actions.[N].action
    optional    string    body    **Definition**:
    Event name
    **Value range: push: push; merge: merge**
    1–1,000 characters.
  --actions.[N].addition_switchers.[N].enable
    optional    boolean    body    **Definition**:
    Whether to force open this operation.
  --actions.[N].addition_switchers.[N].name
    optional    string    body    **Definition**:
    Name of the forced operation
    **Value range**:
    1–1,000 characters.
  --actions.[N].enable
    optional    boolean    body    **Definition**:
    Enabled or not
  --actions.[N].related_role_ids.[N]
    optional    array<string>    body    **Definition**:
    Associated role ID list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --actions.[N].user_ids.[N]
    optional    array<integer>    body    **Definition**:
    User ID list
    **Constraints**:
    N/A
    **Value range**:
    Integer
    **Default value**:
    N/A
  --actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **Definition**:
    Member group ID list
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actions": [
      {
        "action": "value",
        "addition_switchers": [
          {
            "enable": true,
            "name": "value"
          }
        ],
        "enable": true,
        "related_role_ids": [
          {}
        ],
        "user_ids": [
          {}
        ],
        "user_team_ids": [
          {}
        ]
      }
    ],
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "action": "push",
      "addition_switchers": [
        {
          "enable": false,
          "name": "allowed_force_push"
        }
      ],
      "enable": true,
      "roles": [
        {
          "chinese_name": "Administrator",
          "id": 35471438,
          "name": "Administrator",
          "related_role_id": "e134545ad4724ea0b77a00a0fec5cd4c"
        }
      ],
      "user_teams": [
        {
          "id": 312,
          "name": "team1"
        }
      ],
      "users": [
        {
          "avatar_path": null,
          "avatar_url": null,
          "email": null,
          "error_message": null,
          "id": 9087,
          "name": "test11",
          "name_cn": null,
          "nick_name": "",
          "state": "blocked",
          "tenant_name": "devcloud_codehub_l00314597_01",
          "username": "04ef19ad5eaf4b8c9cf2451d3536202d",
          "web_url": null
        }
      ]
    },
    {
      "action": "merge",
      "addition_switchers": null,
      "enable": true,
      "roles": [],
      "user_teams": [],
      "users": []
    }
  ],
  "id": 260,
  "name": "212"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
