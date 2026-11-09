# ListMergeRequestConflictFiles

This API is used to obtain all conflict files.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/conflict-files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --hide_content
    optional    boolean    query    **Definition**
    If true, file conflict details are hidden.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "hide_content": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestConflictFiles/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].old_path
    string    **Definition**
    Old file name.
  [N].new_path
    string    **Definition**
    New file name.
  [N].blob_icon
    string    blob_icon
  [N].blob_path
    string    Blob path
  [N].conflict_type
    string    Conflict type
  [N].content
    string    Content
  [N].content_path
    string    Content path
  [N].sections.[N].conflict
    boolean    Whether conflicts exist
  [N].sections.[N].lines.[N].line_code
    string    Line
  [N].sections.[N].lines.[N].type
    string    Type
  [N].sections.[N].lines.[N].old_line
    integer    Old line
  [N].sections.[N].lines.[N].new_line
    integer    New line
  [N].sections.[N].lines.[N].text
    string    Text
  [N].sections.[N].lines.[N].meta_data.old_pos
    integer    Old column position
  [N].sections.[N].lines.[N].meta_data.new_pos
    integer    New column position
  [N].sections.[N].lines.[N].rich_text
    string    Rich text
  [N].sections.[N].lines.[N].can_receive_suggestion
    boolean    Acceptable suggestion
  [N].sections.[N].id
    string    No.
  [N].type
    string    Type
  [N].error_message
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "blob_icon": "string",
    "blob_path": "string",
    "conflict_type": "string",
    "content": "string",
    "content_path": "string",
    "error_message": "string",
    "new_path": "string",
    "old_path": "string",
    "sections": [
      {
        "conflict": true,
        "id": "string",
        "lines": [
          {
            "can_receive_suggestion": true,
            "line_code": "string",
            "meta_data": {
              "new_pos": 0,
              "old_pos": 0
            },
            "new_line": 0,
            "old_line": 0,
            "rich_text": "string",
            "text": "string",
            "type": "string"
          }
        ]
      }
    ],
    "type": "string"
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
