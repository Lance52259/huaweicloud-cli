# ListSubfiles

Obtain files in the branch directory.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/sub-files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --branch_name
    required    string    path    Branch name.
  --repository_uuid
    required    string    path    Specifies the repository ID.
  --limit
    optional    integer    query    Number of Records
  --offset
    optional    integer    query    Offset
  --path
    optional    string    query    Path
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListSubfiles/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListSubfiles/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "branch_name": "value",
    "repository_uuid": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListSubfiles/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.trees.[N].blob_id
    string    Specifies the storage block ID.
  result.trees.[N].commit.author_email
    string    Author Email
  result.trees.[N].commit.author_name
    string    Author
  result.trees.[N].commit.authored_date
    string    Author Submission Time
  result.trees.[N].commit.committed_date
    string    Submitted
  result.trees.[N].commit.committer_email
    string    Submit Author Email
  result.trees.[N].commit.committer_name
    string    Requester
  result.trees.[N].commit.format
    object    Details about the file change. The format is determined by the stat_format parameter.
  result.trees.[N].commit.id
    string    Submit the corresponding SHA ID.
  result.trees.[N].commit.message
    string    Submitted Information
  result.trees.[N].commit.parent_ids.[N]
    array<string>    Parent Submission ID
  result.trees.[N].file_name
    string    File Name
  result.trees.[N].file_path
    string    File path.
  result.trees.[N].md5
    string    MD5
  result.trees.[N].type
    string    Storage type
  result.total
    integer    By path limit
  status
    string    Response status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "total": 5,
    "trees": [
      {
        "blob_id": "ef69ef5dc0c53022fe52a4d02de15f73d96e055c",
        "commit": {
          "author_email": "CodeHub@huawei.com",
          "author_name": "CodeHub",
          "committed_date": "2019-11-13 11:29:26",
          "committer_email": "CodeHub@huawei.com",
          "committer_name": "CodeHub",
          "id": "1cfd6d81fff948828c7f59bda74c0ef80e53def0",
          "message": "init\n",
          "parent_ids": []
        },
        "file_name": "csharpDemo.png",
        "file_path": "images/csharpDemo.png",
        "md5": "8830d25fe6b4e2cd14d75ddb5cae73a7",
        "type": "blob"
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
