# ListGroupUserGroups

Query the member group list under an organization.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/user-groups`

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
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**:
    ID of a user group in an organization
    **Value range**:
    1–1,000 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton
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
    "search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**:
    User group record ID
  [N].user_group_id
    string    **Definition**:
    User group ID
    **Value range**:
    1–1,000 characters.
  [N].name
    string    **Definition**:
    User group name
    **Value range**:
    1–1,000 characters.
  [N].project_id
    string    **Definition**:
    ID of the project where the user group is located
    **Value range**:
    1–1,000 characters.
  [N].tenant_id
    string    **Definition**:
    ID of the tenant to which the user group belongs
    **Value range**:
    1–1,000 characters.
  [N].group_type
    string    **Definition**:
    Type of the user group
    **Value range**:
    1–1,000 characters.
  [N].member_count
    integer    **Definition**:
    Number of user group members
  [N].created_at
    string    **Definition**:
    Creation time
    **Value range**:
    1–1,000 characters.
  [N].updated_at
    string    **Definition**:
    Update time
    **Value range**:
    1–1,000 characters.
  [N].description
    string    **Definition**:
    Description
    **Value range**:
    1–1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 345,
    "member_count": 1,
    "name": "team1",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
  },
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 346,
    "member_count": 1,
    "name": "team2",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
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
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Project Not Found. Project Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
