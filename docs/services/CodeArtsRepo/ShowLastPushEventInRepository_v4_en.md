# ShowLastPushEventInRepository

This API is used to obtain the latest push event of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/last-push-event`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowLastPushEventInRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ref
    string    **Definition:**
    Branch or tag name.
    **Value range:**
    N/A.
  created_at
    string    **Definition:**
    Creation time.
    **Value range:**
    N/A.
  repository.id
    integer    **Definition:**
    Repository ID.
    **Value range:**
    N/A.
  repository.name
    string    **Definition:**
    Repository name.
    **Value range:**
    N/A.
  repository.path
    string    **Definition:**
    Repository path.
    **Value range:**
    N/A.
  repository.path_with_namespace
    string    **Definition:**
    Complete repository path.
    **Value range:**
    N/A.
  repository.project_name
    string    **Definition:**
    Repository project name.
    **Value range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2025-06-19T21:27:31+08:00",
  "ref": "master",
  "repository": {
    "id": 2112036131,
    "name": "ddddddddddd",
    "path": "ddddddddddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/test",
    "project_name": "kanban"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
