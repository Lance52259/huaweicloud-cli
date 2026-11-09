# ListGroupProtectedBranches

This API is used to obtain the protected branch list of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/protected-branches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --user_actions
    required    boolean    query    **Definition**
    Whether to return data with the user_action structure. The user_action structure is the latest structure. It is recommended that this parameter be transferred to **true**.
    **Constraints**
    true,false
    **Range**
    true,false
    **Default Value**
    No parameter is transferred by default.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**
    Search for content.
    **Constraints**
    Name of the protected branch.
    **Range**
    Name of the protected branch.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value",
    "user_actions": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListGroupProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  [N]
    array<object>    **Definition**
    Protected branches in the repository group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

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
    "name": 3,
    "namespace_id": 2111955766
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
