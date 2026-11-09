# BatchUpdateAppAuthorizations

Assigns application authorization in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/apps/actions/batch-assign-authorization`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_ids.[N]
    required    array<string>    body    Unique ID.
  --authorization_type
    required    string    body    **ALL_USER**: all users
    **ASSIGN_USER**: authorized users
  --del_users.[N].account
    optional    string    body    Account. The account must be in the format of account (group).
  --del_users.[N].account_type
    optional    string    body    Account type:
    **SIMPLE**: common user
    **USER_GROUP**: user group
  --del_users.[N].domain
    optional    string    body    Domain name (mandatory for user groups. If this parameter is left blank, the default value **local.com** is used.)
  --del_users.[N].platform_type
    optional    string    body    Platform type:
    - **AD**: AD domain
    - **LOCAL**: LiteAS
  --users.[N].account
    optional    string    body    Account. The account must be in the format of account (group).
  --users.[N].account_type
    optional    string    body    Account type:
    **SIMPLE**: common user
    **USER_GROUP**: user group
  --users.[N].domain
    optional    string    body    Domain name (mandatory for user groups. If this parameter is left blank, the default value **local.com** is used.)
  --users.[N].platform_type
    optional    string    body    Platform type:
    - **AD**: AD domain
    - **LOCAL**: LiteAS
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchUpdateAppAuthorizations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchUpdateAppAuthorizations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_ids": [
      {}
    ],
    "authorization_type": "ALL_USER",
    "del_users": [
      {
        "account": "zhangsan******@test.com",
        "account_type": "SIMPLE",
        "domain": "siv.**.huawei.com",
        "platform_type": "AD"
      }
    ],
    "users": [
      {
        "account": "zhangsan******@test.com",
        "account_type": "SIMPLE",
        "domain": "siv.**.huawei.com",
        "platform_type": "AD"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchUpdateAppAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
