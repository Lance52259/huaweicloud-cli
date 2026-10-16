# GetRepositoryByProjectId

You are advised to use /{repository_uuid}/status instead of /{repository_uuid}/status.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_uuid
    required    string    path    UUID of the repository, which is used to specify the repository to be viewed.
```

## Examples

```bash
hcloud CodeArtsRepo GetRepositoryByProjectId/v3 --cli-profile=profileName --repository_uuid=value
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
  result.createAt
    string    Created
  result.groupName
    string    Repository group name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group name: Demo00228)
  result.httpUrl
    string    https url
  result.id
    string    Repository UUID, which is returned by the CreateRepository API.
  result.name
    string    Repository name
  result.projectId
    string    Project UUID.
  result.projectIsDelete
    string    Whether the project is deleted
  result.repoId
    string    Warehouse Primary Key ID
  result.sshUrl
    string    ssh url
  result.visibilityLevel
    integer    Indicates whether the repository is visible. The options are 0 (private repository) and 20 (public repository).
  result.webUrl
    string    Web URL Access Path
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "createAt": "2019-10-21 17:49:33",
    "groupName": "Demo00228",
    "httpUrl": "https://codehub.alpha.devcloud.inhuawei.com/Demo00228/testword.git",
    "id": "dadb20863d7d4ef8bc0b4740db7358be",
    "name": "testword",
    "projectId": "4838955a48e2492bbe44b31bc4c272f6",
    "projectIsDelete": "false",
    "repoId": "472210",
    "sshUrl": "git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git",
    "visibilityLevel": 0,
    "webUrl": "https://alpha.devcloud.inhuawei.com/codehub/472210/home"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
