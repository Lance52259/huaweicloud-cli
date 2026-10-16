# ListAppAuthorizations

Queries application authorization.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/apps/{{app_id}}/authorizations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --assign_type
    optional    string    query    Type:
    * **ALL_USER**: all users
    * **ASSIGN_USER**: some users
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Username/User group name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --target_type
    optional    string    query    Type:
    **SIMPLE**: common user
    **USER_GROUP**: user group
```

## Examples

1. Run `hcloud Workspace ListAppAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAppAuthorizations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "assign_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "target_type": "value"
  }
}
```

```bash
hcloud Workspace ListAppAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].account
    string    Account. The account must be in the format of account (group).
  items.[N].domain
    string    Domain name (mandatory for user groups. If this parameter is left blank, the default value **local.com** is used.)
  items.[N].account_type
    string    Account type:
    **SIMPLE**: common user
    **USER_GROUP**: user group
  items.[N].platform_type
    string    Platform type:
    - **AD**: AD domain
    - **LOCAL**: LiteAS
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "account": "zhangsan******@test.com",
      "account_type": "SIMPLE",
      "domain": "siv.**.huawei.com",
      "platform_type": "AD"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
