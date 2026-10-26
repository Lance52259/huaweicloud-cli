# ListAppAuthorizations

Queries application authorization.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/apps/{{app_id}}/authorizations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListAppAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAppAuthorizations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListAppAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
