# ShowRepositoryNavigationOutline

This API is used to obtain the code navigation outline.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/nav/outline`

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

Run `hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --skeleton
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
    "ref": "value",
    "revision": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowRepositoryNavigationOutline/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
  file_path
    string    **Definition**
    File path.
    **Constraints**
    N/A
  revision
    string    **Definition**
    Version number (commit ID).
    **Constraints**
    N/A
  symbols.[N].def.tag_name
    string    **Definition**
    Label name.
    **Constraints**
    N/A
  symbols.[N].def.file_path
    string    **Definition**
    File path.
    **Constraints**
    N/A
  symbols.[N].def.blob
    string    **Definition**
    Blob file ID.
    **Constraints**
    N/A
  symbols.[N].def.line_image
    string    **Definition**
    Brief content in the index row.
    **Constraints**
    N/A
  symbols.[N].def.line_number
    integer    **Definition**
    Row No.
    **Constraints**
    N/A
  symbols.[N].def.range
    string    **Definition**
    Range information.
    **Constraints**
    N/A
  symbols.[N].def.syntax_type
    string    **Definition**
    Syntax type.
    **Constraints**
    N/A
  symbols.[N].def.revision
    string    **Definition**
    Version number (commit ID).
    **Constraints**
    N/A
  symbols.[N].def.extend
    string    **Definition**
    Other information.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "file_path": "Test.java",
  "message": "",
  "result": "0",
  "revision": "23af980a11c164fxxxx3c9e4b8e3f25ba5c9c3aa",
  "symbols": [
    {
      "children": [
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81exxx838149771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static String toJson(Object object) ",
            "line_number": 34,
            "range": "33-41",
            "revision": "23af980a11cxxxd3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "toJson"
          }
        },
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81eb82xxx771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static \u003cT\u003e T fromJson(String json,   lass\u003cT\u003e clazz)                 {",
            "line_number": 51,
            "range": "50-58",
            "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "fromJson"
          }
        },
        {
          "children": null,
          "def": {
            "blob": "69db78cd4b81xxx38149771852e7f7da71",
            "extend": "",
            "file_path": "Test.java",
            "line_image": "public static \u003cT\u003e List\u003cT\u003e fromJsonToList(String json,   lass\u003cT\u003e clazz) {",
            "line_number": 68,
            "range": "67-81",
            "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
            "syntax_type": "method",
            "tag_name": "fromJsonToList"
          }
        }
      ],
      "def": {
        "blob": "69db78cd4b81xxx214838149771852e7f7da71",
        "extend": "",
        "file_path": "Test.java",
        "line_image": "public class JacksonUtils {",
        "line_number": 25,
        "range": "23-82",
        "revision": "23af980a11c164f9c1d3c9e4b8e3f25ba5c9c3aa",
        "syntax_type": "class",
        "tag_name": "JacksonUtils"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
