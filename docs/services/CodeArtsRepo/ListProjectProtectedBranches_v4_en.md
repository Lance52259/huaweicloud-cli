# ListProjectProtectedBranches

This API is used to obtain the protected branch list of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/protected-branches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**:
    Name of the protected branch
    **Value range**:
    1–2,000 characters
  --user_actions
    optional    boolean    query    **Definition**:
    Whether to use the return content of the actions permission point.
    **Value range**:
    1–2,000 characters
  --view
    optional    string    query    **Definition**:
    The value can only be simple, indicating that the simple mode is used and only the name is returned.
    **Value range**:
    1–2,000 characters
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value",
    "user_actions": true,
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    Unique ID of the protected branch.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].name
    string    **Definition**
    Name of the protected branch.
    **Range**
    The value must contain 1 to 1,000 characters.
    **Constraints**
    N/A
    **Default Value**
    N/A
  [N].actions.[N].action
    string    **Definition**:
    Event name
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].enable
    boolean    **Definition**:
    Enabled or not
  [N].actions.[N].users.[N]
    array<object>    User information
  [N].actions.[N].user_teams.[N].id
    integer    **Definition:**
    User group ID.
    **Value range:**
    1–2147483647
  [N].actions.[N].user_teams.[N].name
    string    **Definition:**
    User group name.
    **Value range:**
    N/A.
  [N].actions.[N].roles.[N].id
    integer    **Definition**:
    Unique role ID
  [N].actions.[N].roles.[N].name
    string    **Definition**:
    Role name
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].roles.[N].related_role_id
    string    **Definition**:
    Role ID
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].roles.[N].chinese_name
    string    **Definition**:
    Role name (CN)
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].addition_switchers.[N].name
    string    **Definition**:
    Name of the forced operation
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].addition_switchers.[N].enable
    boolean    **Definition**:
    Whether to force open this operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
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
        "roles": [],
        "user_teams": [],
        "users": []
      },
      {
        "action": "merge",
        "addition_switchers": null,
        "enable": false,
        "roles": null,
        "user_teams": null,
        "users": null
      }
    ],
    "id": 250,
    "name": 3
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
