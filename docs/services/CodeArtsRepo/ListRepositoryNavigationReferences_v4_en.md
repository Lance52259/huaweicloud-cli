# ListRepositoryNavigationReferences

This API is used to obtain the code navigation reference relationships.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/nav/references`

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
  --blob
    required    string    query    **Definition**
    Blob file ID. You can call the API used to [[query file information of a repository](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws)[[query file information of a repository](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws_hk)[query file information of a repository](tag:hcs,hcs_sm) to query the file information of a repository to obtain the ID.
    **Range**
    N/A
  --file_path
    required    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --language
    required    string    query    **Definition**
    Coding language.
    **Range**
    - **C**
    - **C++**
    - **Go**
    - **Java**
    - **JavaScript**
    - **PHP**
    - **Python**
    - **Ruby**
    - **Rust**
  --symbol
    required    string    query    **Definition**
    Search symbol (string selected on the page).
    **Range**
    N/A
  --path
    optional    string    query    **Definition**
    File path.
    **Range**
    1–100,000 characters.
  --ref
    optional    string    query    **Definition**
    Reference, which can be a branch name, label name, or commit ID. If this parameter is not transferred, the default branch is used.
    **Range**
    1–2,000 characters.
  --revision
    optional    string    query    **Definition**
    Version commit ID.
    **Range**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "blob": "value",
    "file_path": "value",
    "language": "value",
    "path": "value",
    "ref": "value",
    "revision": "value",
    "symbol": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryNavigationReferences/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**
    Result identifier.
    **Constraints**
    N/A
  message
    string    **Definition**
    Result message.
    **Constraints**
    N/A
  defs.[N].tag_name
    string    **Definition**
    Label name.
    **Constraints**
    N/A
  defs.[N].file_path
    string    **Definition**
    File path.
    **Constraints**
    N/A
  defs.[N].blob
    string    **Definition**
    Blob file ID.
    **Constraints**
    N/A
  defs.[N].line_image
    string    **Definition**
    Brief content in the index row.
    **Constraints**
    N/A
  defs.[N].line_number
    integer    **Definition**
    Row No.
    **Constraints**
    N/A
  defs.[N].range
    string    **Definition**
    Range information.
    **Constraints**
    N/A
  defs.[N].syntax_type
    string    **Definition**
    Syntax type.
    **Constraints**
    N/A
  defs.[N].revision
    string    **Definition**
    Version number (commit ID).
    **Constraints**
    N/A
  defs.[N].extend
    string    **Definition**
    Other information.
    **Constraints**
    N/A
  refs.[N].tag_name
    string    **Definition**
    Label name.
    **Constraints**
    N/A
  refs.[N].file_path
    string    **Definition**
    File path.
    **Constraints**
    N/A
  refs.[N].blob
    string    **Definition**
    Blob file ID.
    **Constraints**
    N/A
  refs.[N].line_image
    string    **Definition**
    Brief content in the index row.
    **Constraints**
    N/A
  refs.[N].line_number
    integer    **Definition**
    Row No.
    **Constraints**
    N/A
  refs.[N].syntax_type
    string    **Definition**
    Syntax type.
    **Constraints**
    N/A
  refs.[N].revision
    string    **Definition**
    Version number (commit ID).
    **Constraints**
    N/A
  refs.[N].extend
    string    **Definition**
    Other information.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "defs": [],
  "message": "",
  "refs": [
    {
      "blob": "69db78cd4b81ebxxxx38149771852e7f7da71",
      "extend": "",
      "file_path": "Test.java",
      "line_image": "import com.fasterxml.jackson.databind.ObjectMapper;",
      "line_number": 10,
      "revision": "23af980a1xxxxc1d3c9e4b8e3f25ba5c9c3aa",
      "syntax_type": "variable",
      "tag_name": "ObjectMapper"
    },
    {
      "blob": "69db78cd4b81eb82f214838149771852e7f7da71",
      "extend": "",
      "file_path": "Test2.java",
      "line_image": "    private static final ObjectMapper OBJECT_MAPPER = new                 ObjectMapper();",
      "line_number": 26,
      "revision": "23af980a11c1xxxxd3c9e4b8e3f25ba5c9c3aa",
      "syntax_type": "variable",
      "tag_name": "ObjectMapper"
    }
  ],
  "result": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
