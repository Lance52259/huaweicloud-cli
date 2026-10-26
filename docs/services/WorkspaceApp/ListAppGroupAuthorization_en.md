# ListAppGroupAuthorization

Queries authorized users of an application.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-groups/actions/list-authorizations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --account
    optional    string    query    Name of the authorized user (group). Exact query is supported.
  --account_id
    optional    string    query    ID of the user or user group authorized to use an application. Exact query is supported.
  --account_type
    optional    string    query    Type of the authorized user (group). Options:
    - **USER**
    - **USER_GROUP**.
  --app_group_id
    optional    string    query    Application group ID.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListAppGroupAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListAppGroupAuthorization --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "account": "value",
    "account_id": "value",
    "account_type": "value",
    "app_group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListAppGroupAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  authorizations.[N].id
    string    Authorization ID.
  authorizations.[N].account_id
    string    User ID (or user group ID).
  authorizations.[N].account
    string    Name of a user or user group.
  authorizations.[N].app_id
    string    Application ID. (This parameter is left blank for group-based authorization.).
  authorizations.[N].app_name
    string    Application name. (This parameter is left blank for group-based authorization.).
  authorizations.[N].app_group_id
    string    Application group ID.
  authorizations.[N].app_group_name
    string    Application group name.
  authorizations.[N].authorization_type
    string    Authorization type.
    - **APP** (not supported): Application-based authorization.
    - **APP_GROUP** (default): Application group-based authorization.
  authorizations.[N].account_type
    string    User type.
    **USER**: user
    **USER_GROUP**: user group.
  authorizations.[N].platform_type
    string    Platform type. Options:
    - **AD** - AD domain
    - **LOCAL** - LiteAS
    - **SYSTEM** - system built-in.
  authorizations.[N].domain
    string    Domain name.
  authorizations.[N].create_at
    string    Publish time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorizations": [
    {
      "account": "user000",
      "account_type": "USER",
      "app_group_id": "575772274859184146",
      "app_group_name": "Open Test for the API for Creating an Application Group",
      "app_id": "",
      "app_name": "",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-06T14:14:05.576Z",
      "domain": "wksapp***.huawei.com"
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
