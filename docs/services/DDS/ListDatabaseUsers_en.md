# ListDatabaseUsers

This API is used to query details about database users.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-user/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --db_name
    optional    string    query    Specifies the name of the database where the user is located. The default value is "admin".
    - The value must be 1 to 64 characters and can contain only letters (from A to Z or from a to z), digits (from 0 to 9), and underscores (_).
  --limit
    optional    integer    query    Specifies the upper limit of the number of queried records.
    The value ranges from 1 to 100. If this parameter is not transferred, the first 100 DB instances are queried by default.
  --offset
    optional    integer    query    Specifies the index position.
    The value must be greater than or equal to 0. If this parameter is not transferred, the value is 0 by default.
  --user_name
    optional    string    query    Specifies the username.
    - The value must be 1 to 64 characters and can contain only letters (from A to Z or from a to z), digits (from 0 to 9), hyphens (-), and periods (.).
```

## Examples

1. Run `hcloud DDS ListDatabaseUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListDatabaseUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud DDS ListDatabaseUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users
    string    Indicates the information about database users.
  total_count
    integer    Indicates the total number of database users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1,
  "users": "[{\\\"inheritedPrivileges\\\":[{\\\"resource\\\":{\\\"collection\\\":\\\"temproles\\\",\\\"db\\\":\\\"admin\\\"},\\\"actions\\\":[\\\"find\\\"]}],\\\"roles\\\":[{\\\"role\\\":\\\"root\\\",\\\"db\\\":\\\"admin\\\"}],\\\"inheritedRoles\\\":[{\\\"role\\\":\\\"root\\\",\\\"db\\\":\\\"admin\\\"}],\\\"_id\\\":\\\"admin.rwuser\\\",\\\"user\\\":\\\"rwuser\\\",\\\"db\\\":\\\"admin\\\"}]"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
