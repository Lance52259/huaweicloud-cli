# UpdateSecurityResourcePermissionPolicy

This API is used to update a workspace resource permission policy.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/permission-resource/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --policy_id
    required    string    path    ID of the workspace resource permission policy
  --members.[N].member_id
    required    string    body    Member ID
  --members.[N].member_name
    required    string    body    Member name
  --policy_name
    required    string    body    Policy name. It must start with a letter and can contain 2 to 64 characters, including letters, digits, and underscores (_).
  --resources.[N].resource_id
    required    string    body    Resource ID
  --resources.[N].resource_name
    required    string    body    Resource name
  --resources.[N].resource_type
    required    string    body    Resource type. The value can be **DATA_CONNECTION** or **AGENCY**.
  --members.[N].member_type
    optional    string    body    Member type. The value can be **USER**, **USER_GROUP**, or **WORKSPACE_ROLE**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "members": [
      {
        "member_id": "string",
        "member_name": "string",
        "member_type": "USER"
      }
    ],
    "policy_name": "string",
    "resources": [
      {
        "resource_id": "string",
        "resource_name": "string",
        "resource_type": "DATA_CONNECTION"
      }
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateSecurityResourcePermissionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Policy ID
  policy_name
    string    Policy name
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_name
    string    Resource name
  resources.[N].resource_type
    string    Resource type. The value can be **DATA_CONNECTION** or **AGENCY**.
  members.[N].member_id
    string    Member ID
  members.[N].member_name
    string    Member name
  members.[N].member_type
    string    Member type. The value can be **USER**, **USER_GROUP**, or **WORKSPACE_ROLE**.
  create_time
    integer    Creation time
  create_user
    string    Creator
  update_time
    integer    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1698202688247,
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
  "policy_id": "b43927a45a514e93ba70524b28923500",
  "policy_name": "test_dataconnection_permission_policy",
  "resources": [
    {
      "resource_id": "7c8a2d85d917492bb3195377cd9c36be",
      "resource_name": "hive",
      "resource_type": "DATA_CONNECTION"
    }
  ],
  "update_time": 1698202688247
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
