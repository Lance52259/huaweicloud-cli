# ListRepositoryResourcePermissions

This API is used to query the repository permission matrix configuration.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repository/{{repository_id}}/permissions/{{resource_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --resource_name
    required    string    path    **Definition**:
    Resource name
    **Constraints**:
    N/A
    **Value range**:
    - repository: repository
    - code: code.
    - member: member
    - branch: branch
    - tag: tag
    - mr: merge request
    - label: merge request label
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1,
    "resource_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].role_id
    string    **Definition**:
    Role ID
    **Value range**:
    N/A
  [N].role_name
    string    **Definition**:
    Role name
    **Value range**:
    N/A
  [N].role_name_cn
    string    **Definition**:
    Role name (CN)
    **Value range**:
    N/A
  [N].resource_permissions.{*}.permission_id
    integer    **Definition**:
    Permission ID
    **Value range**:
    N/A
  [N].resource_permissions.{*}.action
    string    **Definition**:
    Permission point
    **Value range**:
    N/A
  [N].resource_permissions.{*}.display_name
    string    **Definition**:
    Permission point name (EN)
    **Value range**:
    N/A
  [N].resource_permissions.{*}.display_name_cn
    string    **Definition**:
    Permission point name (CN)
    **Value range**:
    N/A
  [N].resource_permissions.{*}.enabled
    boolean    **Definition**:
    Status
    **Value range**:
    ● true: enabled
    ● false: disabled
  [N].resource_permissions.{*}.editable
    boolean    **Definition**:
    Whether the permission point can be edited
    **Value range**:
    - true: editable
    - false: not editable
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "resource_permissions": {
      "delete": {
        "action": "delete",
        "display_name": "delete",
        "display_name_cn": "Delete",
        "editable": "true",
        "enabled": "true",
        "permission_id": "3"
      },
      "fork": {
        "action": "fork",
        "display_name": "fork",
        "display_name_cn": "fork",
        "editable": "true",
        "enabled": "true",
        "permission_id": "2"
      }
    },
    "role_id": "d0457f74cc5b43d989ded7248f71b4e5",
    "role_name": "Developer",
    "role_name_cn": "Developer"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
