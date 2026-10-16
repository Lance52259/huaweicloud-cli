# GetAllRepositoryByProjectId

This interface is used to obtain the fuzzy search scope of the repository list. If project_id is not specified, fuzzy search by repository name or project name is supported. Otherwise, fuzzy search by repository name is supported.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/projects/{{project_uuid}}/repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_uuid
    required    string    path    Project UUID.
  --page_index
    optional    integer    query    Pagination index, starting from 1.
  --page_size
    optional    integer    query    Specifies the number of records on each page.
  --search
    optional    string    query    Keyword entered for search
```

## Examples

1. Run `hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_uuid": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "search": "value"
  }
}
```

```bash
hcloud CodeArtsRepo GetAllRepositoryByProjectId/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.repositorys.[N].createAt
    string    Created
  result.repositorys.[N].groupName
    string    Repository group name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group name: Demo00228)
  result.repositorys.[N].httpUrl
    string    https url
  result.repositorys.[N].id
    string    Repository UUID, which is returned by the CreateRepository API.
  result.repositorys.[N].name
    string    Repository name
  result.repositorys.[N].projectId
    string    Project UUID.
  result.repositorys.[N].projectIsDelete
    string    Whether the project is deleted
  result.repositorys.[N].repoId
    string    Warehouse Primary Key ID
  result.repositorys.[N].sshUrl
    string    ssh url
  result.repositorys.[N].visibilityLevel
    integer    Indicates whether the repository is visible. The options are 0 (private repository) and 20 (public repository).
  result.repositorys.[N].webUrl
    string    Web URL Access Path
  result.total
    integer    Total number of repositories.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "repositorys": [
      {
        "createAt": "2019-10-15 09:40:26",
        "groupName": "Demo00228",
        "httpUrl": "https://codehub.alpha.devcloud.inhuawei.com/Demo00228/CreatRepository_2qD5i.git",
        "id": "d0457f74cc5b43d989ded7248f71b4e5",
        "name": "CreatRepository_2qD5i",
        "projectId": "4838955a48e2492bbe44b31bc4c272f6",
        "projectIsDelete": "false",
        "repoId": "468480",
        "sshUrl": "git@codehub.alpha.devcloud.inhuawei.com:Demo00228/CreatRepository_2qD5i.git",
        "visibilityLevel": 0,
        "webUrl": "https://alpha.devcloud.inhuawei.com/codehub/468480/home"
      }
    ],
    "status": "success",
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
