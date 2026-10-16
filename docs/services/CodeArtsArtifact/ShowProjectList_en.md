# ShowProjectList

Query repositories associated with projects

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/maven/repository/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    query    project id
```

## Examples

```bash
hcloud CodeArtsArtifact ShowProjectList --cli-profile=profileName --project_id=value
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
  result.[N].id
    string    **Definition**
    Sequence number.
    **Range**
    N/A.
  result.[N].name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.[N].description
    string    **Definition**
    Repository description.
    **Range**
    N/A.
  result.[N].createdTime
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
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
  result.[N].modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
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
  result.[N].format
    string    **Definition**
    Package type.
    **Range**
    **maven2**, **docker**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, and **generic**.
  result.[N].repoType
    string    **Definition**
    Repository type.
    **Range**
    **hosted**: local repository
    **remote**: proxy repository
    **virtual**: virtual repository
  result.[N].includesPattern
    string    **Definition**
    Include Patterns.
    **Range**
    N/A.
  result.[N].excludesPattern
    string    **Definition**
    Exclude Patterns.
    **Range**
    N/A.
  result.[N].url
    string    **Definition**
    Repository URL.
    **Range**
    N/A.
  result.[N].storageSummaryInfo
    string    **Definition**
    **storageSummaryInfo**.
    **Range**
    N/A.
  result.[N].projectId
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.[N].shareRight
    string    **Definition**
    Shared permissions.
    **Range**
    **PROJECT**
  result.[N].deploymentPolicy
    string    **Definition**
    Deployment policies.
    **Range**
    N/A.
  result.[N].repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.[N].displayName
    string    **Definition**
    Repository display name.
    **Range**
    N/A.
  result.[N].policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** and **snapshot**
  result.[N].tabId
    string    **Definition**
    **tab_id** is used to identify a pair of Maven repositories (Release and Snapshot). A **tab_id** indicates a pair of Maven repositories.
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
  result.[N].uri
    string    **Definition**
    **URI**
    **Range**
    N/A.
  result.[N].disable
    boolean    **Definition**
    Repository disabled or not.
    **Range**
    **true**: yes
    **false**: no
  result.[N].packageType
    string    **Definition**
    Package type.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "createdTime": "string",
      "createdUserId": "string",
      "createdUserName": "string",
      "deploymentPolicy": "string",
      "description": "string",
      "disable": true,
      "displayName": "string",
      "domainId": "string",
      "excludesPattern": "string",
      "format": "string",
      "id": "string",
      "includesPattern": "string",
      "modifiedTime": "string",
      "modifiedUserId": "string",
      "modifiedUserName": "string",
      "name": "string",
      "packageType": "string",
      "policy": "string",
      "projectId": "string",
      "region": "string",
      "repoType": "string",
      "repositoryName": "string",
      "shareRight": "string",
      "status": "string",
      "storageSummaryInfo": "string",
      "tabId": "string",
      "uri": "string",
      "url": "string"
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
