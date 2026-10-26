# ListUsersOfGroup

Query users in a user group.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups/{{group_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    User group ID.
  --active_type
    optional    string    query    Activation type.
    - USER_ACTIVATE: The subscriber is activated.
    - ADMIN_ACTIVATE: activated by the administrator
  --description
    optional    string    query    The user description supports fuzzy search.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Maximum number of desktops that can be returned in a pagination query. If this parameter is not specified or is set to 0, the default value 2000 is used. The maximum value is 2000.
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
  --user_name
    optional    string    query    The username supports fuzzy search.
  --user_names
    optional    array<string>    query    Username list. Multiple usernames can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUsersOfGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUsersOfGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "active_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUsersOfGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].id
    string    User ID.
  users.[N].user_name
    string    Desktop username.
  users.[N].domain
    string    Domain to which the user belongs.
  users.[N].user_email
    string    User mailbox.
  users.[N].user_phone
    string    Mobile number of the user.
  users.[N].total_desktops
    integer    Number of desktops of a user.
  users.[N].enterprise_project_id
    string    Enterprise project ID.
  users.[N].description
    string    User description
  total_count
    integer    Total number of users in the user list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "id": "8357fd328c62447d94e452bf49xxxx",
      "user_email": "xx1@mail.com",
      "user_name": "user1",
      "user_phone": "18818008887"
    },
    {
      "id": "8357fd328c62447d94e452bf495xxxx",
      "user_email": "xx2@mail.com",
      "user_name": "user2",
      "user_phone": "18818008888"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
