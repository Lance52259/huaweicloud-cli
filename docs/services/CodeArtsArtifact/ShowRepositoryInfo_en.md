# ShowRepositoryInfo

View repository information

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/repositories/{{repo_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repo_id
    required    string    path    repository id
```

## Examples

```bash
hcloud CodeArtsArtifact ShowRepositoryInfo --cli-profile=profileName --repo_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.status
    string    **Definition**
    Repository status.
    **Range**
    **active**: Normal.
    **delete**: Deleted.
    **disabled**: Invalid.
    **view**: Viewer of self-hosted repos.
    **trash**: Deprecated.
  result.domainId
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.createdTime
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.createdUserId
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.modifiedUserId
    string    **Definition**
    Modifier ID.
    **Range**
    N/A.
  result.modifiedUserName
    string    **Definition**
    Modifier name.
    **Range**
    N/A.
  result.name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.disable
    boolean    **Definition**
    Disabled or not.
    **Range**
    N/A.
  result.format
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
  result.type
    string    **Definition**
    Repository type.
    **Range**
    **hosted**: local repository
    **remote**: proxy repository
    **virtual**: virtual repository
  result.policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** or **snapshot**
  result.tabId
    string    **Definition**
    **tab_id** is used to identify a pair of Maven repositories (Release and Snapshot). A **tab_id** indicates a pair of Maven repositories.
    **Range**
    N/A.
  result.repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.displayName
    string    **Definition**
    Repository name displayed.
    **Range**
    N/A.
  result.description
    string    **Definition**
    Repository description.
    **Range**
    N/A.
  result.snapshot
    string    **Definition**
    Snapshot repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.release
    string    **Definition**
    Release repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.npm
    string    **Definition**
    **npm**.
    **Range**
    N/A.
  result.snapshotStatus
    string    **Definition**
    Snapshot repository status.
    **Range**
    N/A.
  result.releaseStatus
    string    **Definition**
    Release repository status.
    **Range**
    N/A.
  result.projectId
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.includesPattern
    string    **Definition**
    Include Patterns.
    **Range**
    N/A.
  result.repositoryIds.[N]
    array<string>    **Definition**
    Repository ID list.
    **Range**
    N/A.
  result.uri
    string    **Definition**
    **URI**.
    **Range**
    N/A.
  result.deploymentPolicy
    string    **Definition**
    Deployment policies.
    **Range**
    N/A.
  result.repositories.[N]
    array<string>    **Definition**
    Repository list.
    **Range**
    N/A.
  result.parentRepoName
    string    **Definition**
    Parent repository name.
    **Range**
    N/A.
  result.userName
    string    **Definition**
    Username.
    **Range**
    N/A.
  result.password
    string    **Definition**
    Password.
    **Range**
    N/A.
  result.remoteUrl
    string    **Definition**
    Proxy repository address.
    **Range**
    N/A.
  result.defaultDeployRepository
    string    **Definition**
    Default repository.
    **Range**
    N/A.
  result.remoteType
    string    **Definition**
    Proxy repository type.
    **Range**
    **public**: public proxy repository
    **customize**: custom proxy repository
  result.proxy
    string    **Definition**
    Proxy.
    **Range**
    N/A.
  result.allowAnonymous
    boolean    **Definition**
    Anonymous download allowed or not.
    **Range**
    N/A.
  result.autoCleanSnapshot
    boolean    **Definition**
    Automatic snapshot version clearing enabled or not.
    **Range**
    N/A.
  result.snapshotAliveDays
    string    **Definition**
    Validity period of a snapshot version, in days.
    **Range**
    N/A.
  result.maxUniqueSnapshots
    string    **Definition**
    Max. number of snapshots.
    **Range**
    N/A.
  result.shareRight
    string    **Definition**
    Shared permissions.
    **Range**
    **PROJECT**
  result.nexuRepo
    boolean    **Definition**
    Nexus repository or not.
    **Range**
    N/A.
  result.url
    string    **Definition**
    Repository URL.
    **Range**
    N/A.
  result.packageType
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "allowAnonymous": true,
    "autoCleanSnapshot": true,
    "createdTime": "string",
    "createdUserId": "string",
    "createdUserName": "string",
    "defaultDeployRepository": "string",
    "deploymentPolicy": "string",
    "description": "string",
    "disable": true,
    "displayName": "string",
    "domainId": "string",
    "format": "string",
    "includesPattern": "string",
    "maxUniqueSnapshots": "string",
    "modifiedTime": "string",
    "modifiedUserId": "string",
    "modifiedUserName": "string",
    "name": "string",
    "nexuRepo": true,
    "npm": "string",
    "packageType": "string",
    "parentRepoName": "string",
    "password": "string",
    "policy": "string",
    "projectId": "string",
    "proxy": "string",
    "region": "string",
    "release": "string",
    "releaseStatus": "string",
    "remoteType": "string",
    "remoteUrl": "string",
    "repositories": [
      "string"
    ],
    "repositoryIds": [
      "string"
    ],
    "repositoryName": "string",
    "shareRight": "string",
    "snapshot": "string",
    "snapshotAliveDays": "string",
    "snapshotStatus": "string",
    "status": "string",
    "tabId": "string",
    "type": "string",
    "uri": "string",
    "url": "string",
    "userName": "string"
  },
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
