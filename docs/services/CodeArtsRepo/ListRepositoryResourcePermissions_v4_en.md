# ListRepositoryResourcePermissions

This API is used to query the repository permission matrix configuration.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repository/{{repository_id}}/permissions/{{resource_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsRepo ListRepositoryResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
