# CreateArtifactory

Create a non-Maven repository

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `POST /cloudartifact/v5/artifact/`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --format
    required    string    body    Repository format
  --includes_pattern
    required    string    body    Path whitelist
  --repository_name
    required    string    body    Repository name
  --type
    required    string    body    Repository type
  --description
    optional    string    body    Repository description
  --project_id
    optional    string    body    Project id
  --share_right
    optional    string    body    Shared policy
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact CreateArtifactory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact CreateArtifactory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "format": "string",
    "includes_pattern": "string",
    "project_id": "string",
    "repository_name": "string",
    "share_right": "string",
    "type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact CreateArtifactory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  result.artifactory.status
    string    **Definition**
    Repository status.
    **Range**
    **active**: Normal.
    **delete**: Deleted.
    **disabled**: Invalid.
    **view**: Viewer of self-hosted repos.
    **trash**: Deprecated.
  result.artifactory.domainId
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.artifactory.region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.artifactory.createdTime
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.artifactory.modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.artifactory.createdUserId
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.artifactory.createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.artifactory.modifiedUserId
    string    **Definition**
    Modifier ID.
    **Range**
    N/A.
  result.artifactory.modifiedUserName
    string    **Definition**
    Modifier name.
    **Range**
    N/A.
  result.artifactory.name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.artifactory.disable
    boolean    **Definition**
    Disabled or not.
    **Range**
    N/A.
  result.artifactory.format
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
  result.artifactory.type
    string    **Definition**
    Repository type.
    **Range**
    **hosted**: local repository
    **remote**: proxy repository
    **virtual**: virtual repository
  result.artifactory.policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** or **snapshot**
  result.artifactory.tabId
    string    **Definition**
    **tab_id** is used to identify a pair of Maven repositories (Release and Snapshot). A **tab_id** indicates a pair of Maven repositories.
    **Range**
    N/A.
  result.artifactory.repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.artifactory.displayName
    string    **Definition**
    Repository name displayed.
    **Range**
    N/A.
  result.artifactory.description
    string    **Definition**
    Repository description.
    **Range**
    N/A.
  result.artifactory.snapshot
    string    **Definition**
    Snapshot repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.artifactory.release
    string    **Definition**
    Release repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.artifactory.npm
    string    **Definition**
    **npm**.
    **Range**
    N/A.
  result.artifactory.snapshotStatus
    string    **Definition**
    Snapshot repository status.
    **Range**
    N/A.
  result.artifactory.releaseStatus
    string    **Definition**
    Release repository status.
    **Range**
    N/A.
  result.artifactory.projectId
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.artifactory.includesPattern
    string    **Definition**
    Include Patterns.
    **Range**
    N/A.
  result.artifactory.repositoryIds.[N]
    array<string>    **Definition**
    Repository ID list.
    **Range**
    N/A.
  result.artifactory.uri
    string    **Definition**
    **URI**.
    **Range**
    N/A.
  result.artifactory.deploymentPolicy
    string    **Definition**
    Deployment policies.
    **Range**
    N/A.
  result.artifactory.repositories.[N]
    array<string>    **Definition**
    Repository list.
    **Range**
    N/A.
  result.artifactory.parentRepoName
    string    **Definition**
    Parent repository name.
    **Range**
    N/A.
  result.artifactory.userName
    string    **Definition**
    Username.
    **Range**
    N/A.
  result.artifactory.password
    string    **Definition**
    Password.
    **Range**
    N/A.
  result.artifactory.remoteUrl
    string    **Definition**
    Proxy repository address.
    **Range**
    N/A.
  result.artifactory.defaultDeployRepository
    string    **Definition**
    Default repository.
    **Range**
    N/A.
  result.artifactory.remoteType
    string    **Definition**
    Proxy repository type.
    **Range**
    **public**: public proxy repository
    **customize**: custom proxy repository
  result.artifactory.proxy
    string    **Definition**
    Proxy.
    **Range**
    N/A.
  result.artifactory.allowAnonymous
    boolean    **Definition**
    Anonymous download allowed or not.
    **Range**
    N/A.
  result.artifactory.autoCleanSnapshot
    boolean    **Definition**
    Automatic snapshot version clearing enabled or not.
    **Range**
    N/A.
  result.artifactory.snapshotAliveDays
    string    **Definition**
    Validity period of a snapshot version, in days.
    **Range**
    N/A.
  result.artifactory.maxUniqueSnapshots
    string    **Definition**
    Max. number of snapshots.
    **Range**
    N/A.
  result.artifactory.shareRight
    string    **Definition**
    Shared permissions.
    **Range**
    **PROJECT**
  result.artifactory.nexuRepo
    boolean    **Definition**
    Nexus repository or not.
    **Range**
    N/A.
  result.artifactory.url
    string    **Definition**
    Repository URL.
    **Range**
    N/A.
  result.artifactory.packageType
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
    "artifactory": {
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
    }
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
