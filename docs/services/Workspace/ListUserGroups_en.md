# ListUserGroups

Query user groups. Pagination is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    optional    string    query    Filter by the domain name of a user group.
  --keyword
    optional    string    query    Specifies the search keyword of a user group. For example, fuzzy query by group name.
  --limit
    optional    string    query    Limits the quantity of returned user groups in pagination query. If this parameter is not specified or is set to 0, the default value **100** is used. The value starts from 1 and the maximum value is 100.
  --offset
    optional    string    query    Specifies the start position of pagination query. The value starts from 0. The default value is **0**. This parameter must be used together with **limit**.
  --platform_type
    optional    array<string>    query    User type.
    * **AD**: AD domain user
    * **LOCAL**: local LiteAS user
    * **UOS**: UOS domain user
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUserGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUserGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "keyword": "value",
    "limit": "value",
    "offset": "value",
    "platform_type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUserGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of user groups that meet the search criteria.
  user_groups.[N].name
    string    User group name.
  user_groups.[N].id
    string    User group ID.
  user_groups.[N].create_time
    string    Time when a user group is created. The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.SSSZ.
  user_groups.[N].description
    string    User group description.
  user_groups.[N].user_quantity
    integer    Number of users in the user list.
  user_groups.[N].realm_id
    string    User group domain ID.
  user_groups.[N].platform_type
    string    Type of a user group.
    * AD: AD domain user group
    * LOCAL: local LiteAS user group
  user_groups.[N].group_dn
    string    Name of a user group.
  user_groups.[N].domain
    string    Domain name of a user group.
  user_groups.[N].sid
    string    SID of a user group.
  user_groups.[N].total_desktops
    integer    Number of users in the user list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1,
  "user_groups": [
    {
      "create_time": "string",
      "description": "string",
      "domain": "string",
      "group_dn": "string",
      "id": "string",
      "name": "string",
      "parent": {},
      "platform_type": "AD",
      "realm_id": "string",
      "sid": "string",
      "total_desktops": 0,
      "user_quantity": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
