# ShowMavenInfo

Query the Maven repository list and account password of a tenant. Cross-tenant Maven repository list and account password are supported

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/maven/info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access
    optional    string    query    r or rw
  --default
    optional    string    query    Whether to return the default repository. The options are true and false
  --ids
    optional    string    query    Repository IDs. Use commas (,) to separate multiple repository IDs
  --policy
    optional    string    query    snapshot or releases
  --project_id
    optional    string    query    Project id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ShowMavenInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ShowMavenInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "access": "value",
    "default": "value",
    "ids": "value",
    "policy": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ShowMavenInfo --cli-profile=profileName --cli-jsonInput=request.json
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
  result.[N].username
    string    **Definition**
    Account.
    **Range**
    N/A.
  result.[N].password
    string    **Definition**
    Password.
    **Range**
    N/A.
  result.[N].status
    string    **Definition**
    Repository status.
    **Range**
    **active**: Normal.
    **delete**: Deleted.
    **disabled**: Invalid.
    **view**: Viewer of self-hosted repos.
    **trash**: Deprecated.
  result.[N].domainId
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.[N].region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.[N].createdTime
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.[N].modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.[N].createdUserId
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.[N].createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.[N].modifiedUserId
    string    **Definition**
    Modifier ID.
    **Range**
    N/A.
  result.[N].modifiedUserName
    string    **Definition**
    Modifier name.
    **Range**
    N/A.
  result.[N].name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.[N].disable
    boolean    **Definition**
    Disabled or not.
    **Range**
    N/A.
  result.[N].format
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
  result.[N].type
    string    **Definition**
    Repository type.
    **Range**
    **hosted**: local repository
    **remote**: proxy repository
    **virtual**: virtual repository
  result.[N].policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** or **snapshot**
  result.[N].tabId
    string    **Definition**
    **tab_id** is used to identify a pair of Maven repositories (Release and Snapshot). A **tab_id** indicates a pair of Maven repositories.
    **Range**
    N/A.
  result.[N].repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.[N].displayName
    string    **Definition**
    Repository name displayed.
    **Range**
    N/A.
  result.[N].description
    string    **Definition**
    Repository description.
    **Range**
    N/A.
  result.[N].snapshot
    string    **Definition**
    Snapshot repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.[N].release
    string    **Definition**
    Release repository name. Either **Release** or **Snapshot** or both must be selected.
    **Range**
    N/A.
  result.[N].npm
    string    **Definition**
    **npm**.
    **Range**
    N/A.
  result.[N].snapshotStatus
    string    **Definition**
    Snapshot repository status.
    **Range**
    N/A.
  result.[N].releaseStatus
    string    **Definition**
    Release repository status.
    **Range**
    N/A.
  result.[N].projectId
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.[N].includesPattern
    string    **Definition**
    Include Patterns.
    **Range**
    N/A.
  result.[N].repositoryIds.[N]
    array<string>    **Definition**
    Repository ID list.
    **Range**
    N/A.
  result.[N].uri
    string    **Definition**
    **URI**.
    **Range**
    N/A.
  result.[N].deploymentPolicy
    string    **Definition**
    Deployment policies.
    **Range**
    N/A.
  result.[N].repositories.[N]
    array<string>    **Definition**
    Repository list.
    **Range**
    N/A.
  result.[N].parentRepoName
    string    **Definition**
    Parent repository name.
    **Range**
    N/A.
  result.[N].userName
    string    **Definition**
    Username.
    **Range**
    N/A.
  result.[N].remoteUrl
    string    **Definition**
    Proxy repository address.
    **Range**
    N/A.
  result.[N].defaultDeployRepository
    string    **Definition**
    Default repository.
    **Range**
    N/A.
  result.[N].remoteType
    string    **Definition**
    Proxy repository type.
    **Range**
    **public**: public proxy repository
    **customize**: custom proxy repository
  result.[N].proxy
    string    **Definition**
    Proxy.
    **Range**
    N/A.
  result.[N].allowAnonymous
    boolean    **Definition**
    Anonymous download allowed or not.
    **Range**
    N/A.
  result.[N].autoCleanSnapshot
    boolean    **Definition**
    Automatic snapshot version clearing enabled or not.
    **Range**
    N/A.
  result.[N].snapshotAliveDays
    string    **Definition**
    Validity period of a snapshot version, in days.
    **Range**
    N/A.
  result.[N].maxUniqueSnapshots
    string    **Definition**
    Max. number of snapshots.
    **Range**
    N/A.
  result.[N].shareRight
    string    **Definition**
    Shared permissions.
    **Range**
    **PROJECT**
  result.[N].nexuRepo
    boolean    **Definition**
    Nexus repository or not.
    **Range**
    N/A.
  result.[N].url
    string    **Definition**
    Repository URL.
    **Range**
    N/A.
  result.[N].packageType
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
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
      "userName": "string",
      "username": "string"
    }
  ],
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
