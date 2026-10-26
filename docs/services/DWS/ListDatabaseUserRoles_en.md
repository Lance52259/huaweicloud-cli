# ListDatabaseUserRoles

Query the roles of a user.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/db-manager/users/{{name}}/roles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --name
    required    string    path    **Parameter Description**:
    User name or role name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --limit
    optional    string    query    **Parameter Description**:
    Page size.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    1000
  --offset
    optional    string    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
  --query_all
    optional    string    query    **Parameter Description**:
    Whether to query all roles, including system roles.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListDatabaseUserRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListDatabaseUserRoles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "query_all": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListDatabaseUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  roles.[N].name
    string    **Parameter Description**:
    Role name.
    **Value Range**:
    N/A.
  roles.[N].desc
    string    **Parameter Description**:
    Role description.
    **Value Range**:
    N/A.
  roles.[N].permission
    boolean    **Parameter Description**:
    Whether to grant specific permissions to a role.
    **Value Range**:
    N/A.
  roles.[N].grant_with
    boolean    **Parameter Description**:
    Whether the role can grant its permissions to other roles.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 6,
  "roles": [
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_analyze_any",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_read_all_stats",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_signal_backend",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "gs_role_vacuum_any",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "s_7fdc8198",
      "permission": false
    },
    {
      "desc": "",
      "grant_with": false,
      "name": "s_b31e8979",
      "permission": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
