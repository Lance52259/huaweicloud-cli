# ListSecurityResourcePermissions

This API is used to query workspace resource permission policies.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --limit
    optional    integer    query    limit
  --member_name
    optional    string    query    member name
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameter. The options are **NAME** and **UPDATE_TIME**.
  --order_by_asc
    optional    boolean    query    Indicates whether to sort in ascending order
  --policy_name
    optional    string    query    Policy name
  --resource_name
    optional    string    query    Name of an authorized resource
```

## Examples

1. Run `hcloud DataArtsStudio ListSecurityResourcePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityResourcePermissions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "member_name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "policy_name": "value",
    "resource_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityResourcePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of workspace resource permission policies
  policies.[N].policy_id
    string    Policy ID
  policies.[N].policy_name
    string    Policy name
  policies.[N].resources.[N].resource_id
    string    Resource ID
  policies.[N].resources.[N].resource_name
    string    Resource name
  policies.[N].resources.[N].resource_type
    string    Resource type. The value can be **DATA_CONNECTION** or **AGENCY**.
  policies.[N].members.[N].member_id
    string    Member ID
  policies.[N].members.[N].member_name
    string    Member name
  policies.[N].members.[N].member_type
    string    Member type. The value can be **USER**, **USER_GROUP**, or **WORKSPACE_ROLE**.
  policies.[N].create_time
    integer    Creation time
  policies.[N].create_user
    string    Creator
  policies.[N].update_time
    integer    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "create_time": 1698202688000,
      "create_user": "ei_dayu_test_01",
      "members": [
        {
          "member_id": "fea96c90024711b8bf8d6886407b814b",
          "member_name": "common_user",
          "member_type": "USER"
        },
        {
          "member_id": "0833a5736980d53b0f22c0102ffcbfc0",
          "member_name": "ei_dayu_test_usergroup_01",
          "member_type": "USER_GROUP"
        }
      ],
      "policy_id": "fea96c90024711b8bf8d6886407b814b",
      "policy_name": "test_permission_resource",
      "resources": [
        {
          "resource_id": "7c8a2d85d917492bb3195377cd9c36be",
          "resource_name": "hive",
          "resource_type": "DATA_CONNECTION"
        }
      ],
      "update_time": 1698202688000
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
