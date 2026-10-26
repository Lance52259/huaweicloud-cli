# ShowProjectRelatedRepository

This API is used to quickly query the project list, including the association between repositories and projects, for repository management and collaboration.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /v5/maven/project/repository`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of records on each page in a pagination query.
    **Constraints**
    N/A
    **Range**
    1–2,147,483,647
    **Default value**
    **10**
  --offset
    optional    integer    query    **Definition**
    Start position for pagination query.
    **Constraints**
    N/A
    **Range**
    0–2,147,483,647
    **Default value**
    **0**
  --repo_id
    optional    string    query    **Definition**
    Repository ID. The format is *{region}*\_*{domainId}*\_*{format}*\_*{sequence}*. You can find the repository ID on the **General** page of your self-hosted repos. It is the string located between the last two slashes (/) in **Repo URL**. For example, if the repository address is https://devrepo.devcloud.abcde.abc.xyz.com/artgalaxy/abcde_09d2ca2f5080d5b60f51c00ae5bad0a0_maven_2_50/, abcde_09d2ca2f5080d5b60f51c00ae5bad0a0_maven_2_50 is the repository ID.
    **Constraints**
    N/A
    **Range**
    The following types are supported in the repository ID:
    - npm
    - go
    - pypi
    - rpm
    - composer
    - maven
    - debian
    - conan
    - nuget
    - docker2
    - cocoapods
    **Default value**
    N/A
  --search_name
    optional    string    query    **Definition**
    Project name. Fuzzy query is supported.
    **Constraints**
    N/A
    **Range**
    A maximum of 200 characters are allowed.
    **Default value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ShowProjectRelatedRepository --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ShowProjectRelatedRepository --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "repo_id": "value",
    "search_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ShowProjectRelatedRepository --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the project list query, which can be successful or failed.
    **Range**
    - **success**: The project list is queried successfully.
    - **error**: Failed to query the project list.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.id
    string    **Definition**
    Project sequence number.
    **Range**
    N/A
  result.name
    string    **Definition**
    Project name.
    **Range**
    N/A
  result.status
    string    **Definition**
    Project status (This parameter does not return any value. Ignore it.)
    **Range**
    No value is returned for this parameter. Ignore it.
  result.project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  result.created_time
    string    **Definition**
    Time when the project is created.
    **Range**
    Format: *yyyy-MM-dd HH:mm:ss*
  result.repository_num
    integer    **Definition**
    Number of repositories.
    **Range**
    N/A
  result.total
    integer    **Definition**
    Total number of projects (This parameter does not return any value. Ignore it.)
    **Range**
    No value is returned for this parameter. Ignore it.
  result.repository_id
    string    **Definition**
    Repository ID.
    **Range**
    N/A
  result.region
    string    **Definition**
    Region of the project.
    **Range**
    N/A
  result.domain_id
    string    **Definition**
    Tenant ID.
    **Range**
    N/A
  result.ids.[N]
    array<string>    **Definition**
    Project sequence number list. (This parameter does not return any value. Ignore it.)
    **Range**
    No value is returned for this parameter. Ignore it.
  result.total_records
    integer    **Definition**
    Total number of projects.
    **Range**
    N/A
  result.associated
    boolean    **Definition**
    Whether the repository ID in the request is associated with the project.
    **Range**
    - **true**: The repository is associated with the project.
    - **false**: The repository is not associated with the project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "associated": true,
    "created_time": "string",
    "domain_id": "string",
    "id": "string",
    "ids": [
      "string"
    ],
    "name": "string",
    "project_id": "string",
    "project_info": [
      null
    ],
    "region": "string",
    "repository_id": "string",
    "repository_num": 0,
    "status": "string",
    "total": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
