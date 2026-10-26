# ListAllRepositories

Skip the number of artifacts in the repository when querying repository details

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tenant_id
    required    string    path    Tenant id
  --format
    optional    string    query    Repository format
  --format_list
    optional    string    query    Repository format list
  --group_id
    optional    string    query    Group id
  --in_project
    optional    boolean    query    Whether it is in project or not
  --is_need_paging
    optional    boolean    query    Whether paging is required
  --is_recycle_bin
    optional    boolean    query    Whether a file is in the recycle bin
  --page_no
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Page size
  --qname
    optional    string    query    Query content
  --sort
    optional    string    query    Sorting type
  --type
    optional    string    query    Repository type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ListAllRepositories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListAllRepositories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "tenant_id": "value"
  },
  "query": {
    "format": "value",
    "format_list": "value",
    "group_id": "value",
    "in_project": true,
    "is_need_paging": true,
    "is_recycle_bin": true,
    "page_no": 1,
    "page_size": 1,
    "qname": "value",
    "sort": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ListAllRepositories --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total
    integer    **Definition**
    Total number.
    **Range**
    N/A.
  result.repositories.[N].id
    string    **Definition**
    **id**.
    **Range**
    N/A.
  result.repositories.[N].status
    string    **Definition**
    Repository status.
    **Range**
    **active**: Normal.
    **delete**: Deleted.
    **disabled**: Invalid.
    **view**: Viewer of self-hosted repos.
    **trash**: Deprecated.
  result.repositories.[N].domainId
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.repositories.[N].region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.repositories.[N].createdTime
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.repositories.[N].modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.repositories.[N].createdUserId
    string    **Definition**
    Creator ID.
    **Range**
    N/A.
  result.repositories.[N].createdUserName
    string    **Definition**
    Creator name.
    **Range**
    N/A.
  result.repositories.[N].modifiedUserId
    string    **Definition**
    Modifier ID.
    **Range**
    N/A.
  result.repositories.[N].modifiedUserName
    string    **Definition**
    Modifier name.
    **Range**
    N/A.
  result.repositories.[N].name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.repositories.[N].disable
    boolean    **Definition**
    Disabled or not.
    **Range**
    N/A.
  result.repositories.[N].format
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
  result.repositories.[N].repoType
    string    **Definition**
    Repository type.
    **Range**
    **hosted**: local repository
    **remote**: proxy repository
    **virtual**: virtual repository
  result.repositories.[N].policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** or **snapshot**
  result.repositories.[N].tabId
    string    **Definition**
    **tab_id** is used to identify a pair of Maven repositories (Release and Snapshot). A **tab_id** indicates a pair of Maven repositories.
    **Range**
    N/A.
  result.repositories.[N].repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.repositories.[N].displayName
    string    **Definition**
    Repository name displayed.
    **Range**
    N/A.
  result.repositories.[N].description
    string    **Definition**
    Repository description.
    **Range**
    N/A.
  result.repositories.[N].projectId
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.repositories.[N].includesPattern
    string    **Definition**
    Include Patterns.
    **Range**
    N/A.
  result.repositories.[N].deploymentPolicy
    string    **Definition**
    Deployment policies.
    **Range**
    N/A.
  result.repositories.[N].shareRight
    string    **Definition**
    Shared permissions.
    **Range**
    **PROJECT**
  result.repositories.[N].url
    string    **Definition**
    Repository URL.
    **Range**
    N/A.
  result.repositories.[N].packageType
    string    **Definition**
    Package type.
    **Range**
    **maven**, **maven2**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, **generic**, **helm**, **conda**, and **huggingfaceml**.
  result.repositories.[N].storageSummaryInfo.filesCount
    integer    **Definition**
    Total number of files.
    **Range**
    N/A.
  result.repositories.[N].storageSummaryInfo.usedSpace
    string    **Definition**
    Occupied space.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "repositories": [
      {
        "createdTime": "string",
        "createdUserId": "string",
        "createdUserName": "string",
        "deploymentPolicy": "string",
        "description": "string",
        "disable": true,
        "displayName": "string",
        "domainId": "string",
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
        "storageSummaryInfo": {
          "filesCount": 0,
          "usedSpace": "string"
        },
        "tabId": "string",
        "url": "string"
      }
    ],
    "total": 0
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
