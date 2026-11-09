# BatchDeleteAppGroupAuthorization

Removes specified users from application group authorization. Then, the removed users cannot access the application group. If the operation is repeated, the operation is successful.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/actions/batch-delete-authorization`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. Options:
    - **zh-cn**: Chinese
    - **en-us**: English
    - **fr-fr**: French.
  --accounts.[N].account
    required    string    body    Username or user group name. The type is determined by **account_type**.
    **USER**: username
    **USER_GROUP**: user group name
  --accounts.[N].account_type
    required    string    body    User type.
    **USER**: user
    **USER_GROUP**: user group.
  --app_group_ids.[N]
    required    array<string>    body    Application group ID. A maximum of 10 application groups can be operated at a time.
  --accounts.[N].domain
    optional    string    body    Domain name.
  --accounts.[N].email
    optional    string    body    Email.
  --accounts.[N].id
    optional    string    body    User ID or user group ID. The type is determined by **account_type**.
    For the user group type, the user group ID is required.
    **USER**: user ID
    **USER_GROUP**: user group ID
  --accounts.[N].platform_type
    optional    string    body    Platform type. Options:
    - **AD** - AD domain
    - **LOCAL** - LiteAS
    - **SYSTEM** - system built-in.
  --accounts.[N].telephone_number
    optional    string    body    Mobile phone.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "accounts": [
      {
        "account": "zhangsan*",
        "account_type": "USER",
        "domain": "siv.***.huawei.com",
        "email": "email**@huawei.com",
        "id": "zhangsan*",
        "platform_type": "AD",
        "telephone_number": "13****00"
      }
    ],
    "app_group_ids": [
      {}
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
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
