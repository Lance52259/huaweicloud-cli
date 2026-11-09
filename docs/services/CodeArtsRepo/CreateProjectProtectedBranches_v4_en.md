# CreateProjectProtectedBranches

This API is used to create a protected branch under a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/protected-branches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {
        "action": "push",
        "addition_switchers": [
          {
            "enable": true,
            "name": "string"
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
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Unique ID of the protected branch.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Name of the protected branch.
    **Range**
    The value must contain 1 to 1,000 characters.
    **Constraints**
    N/A
    **Default Value**
    N/A
  actions.[N].action
    string    **Definition**:
    Event name
    **Value range**:
    1–1,000 characters.
  actions.[N].enable
    boolean    **Definition**:
    Enabled or not
  actions.[N].users.[N]
    array<object>    User information
  actions.[N].user_teams.[N].id
    integer    **Definition:**
    User group ID.
    **Value range:**
    1–2147483647
  actions.[N].user_teams.[N].name
    string    **Definition:**
    User group name.
    **Value range:**
    N/A.
  actions.[N].roles.[N].id
    integer    **Definition**:
    Unique role ID
  actions.[N].roles.[N].name
    string    **Definition**:
    Role name
    **Value range**:
    1–1,000 characters.
  actions.[N].roles.[N].related_role_id
    string    **Definition**:
    Role ID
    **Value range**:
    1–1,000 characters.
  actions.[N].roles.[N].chinese_name
    string    **Definition**:
    Role name (CN)
    **Value range**:
    1–1,000 characters.
  actions.[N].addition_switchers.[N].name
    string    **Definition**:
    Name of the forced operation
    **Value range**:
    1–1,000 characters.
  actions.[N].addition_switchers.[N].enable
    boolean    **Definition**:
    Whether to force open this operation.
```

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
