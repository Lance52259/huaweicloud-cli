# CreateCommit

Multiple files in different directories can be submitted at a time. If the directory does not exist, the system automatically creates a directory. The forcible overwrite option is supported. When the forcible overwrite flag is set to true, the conflict is ignored and the configuration is forcibly submitted.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/projects/{{repo_id}}/repository/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repo_id
    required    integer    path    Warehouse Short ID
  --actions.[N].action
    required    string    body    Operations to be performed: create, delete, move, update, and chmod
  --actions.[N].file_path
    required    string    body    Full path of a file. For example, lib/class.rb.
  --branch
    required    string    body    Target Branch
  --commit_message
    required    string    body    Details
  --actions.[N].content
    optional    string    body    File content. This parameter is mandatory for the create and update operations. A move operation that does not specify content retains the existing file content, and any other value of the content overwrites the file content.
  --actions.[N].encoding
    optional    string    body    File encoding: text and base64. The default value is text.
  --actions.[N].execute_filemode
    optional    boolean    body    Enables or disables the execution mode of a file. This parameter is valid only when the chmod command is executed.
  --actions.[N].last_commit_id
    optional    string    body    Last known submission ID. This parameter is valid only when the update, move, or delete operation is performed.
  --actions.[N].previous_path
    optional    string    body    Original full path of the file to be moved. For example, lib/class1.rb. This parameter is valid only when the move operation is performed.
  --author_email
    optional    string    body    Submit the author's e-mail address
  --author_name
    optional    string    body    Name of the author who submits the application.
  --force
    optional    boolean    body    Indicates whether to overwrite the target branch. When true, overwrite the target branch with a new commit based on start_branch.
  --start_branch
    optional    string    body    New branch name when a branch is created.
  --stats
    optional    boolean    body    Indicates whether to include submission statistics. The default value is true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateCommit/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateCommit/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {
        "action": "string",
        "content": "string",
        "encoding": "string",
        "execute_filemode": true,
        "file_path": "string",
        "last_commit_id": "string",
        "previous_path": "string"
      }
    ],
    "author_email": "string",
    "author_name": "string",
    "branch": "string",
    "commit_message": "string",
    "force": true,
    "start_branch": "string",
    "stats": true
  },
  "path": {
    "repo_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateCommit/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.id
    string    Submit the corresponding SHA ID.
  result.short_id
    string    Submit the corresponding short SHA ID.
  result.title
    string    Submit Title
  result.author_name
    string    Author
  result.author_email
    string    Author Email
  result.committer_name
    string    Requester
  result.committer_email
    string    Submit Author Email
  result.created_at
    string    Created
  result.message
    string    Details
  result.parent_ids.[N]
    array<string>    Parent Submission ID
  result.committed_date
    string    Submitted
  result.authored_date
    string    Author Submission Time
  result.stats.additions
    integer    Number of lines added due to changes
  result.stats.deletions
    integer    Change the number of deleted rows.
  result.stats.total
    integer    Total number of changed lines.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "author_email": null,
    "author_name": "devcloud_codehub_l00314597_01",
    "authored_date": null,
    "committed_date": "2021-09-26T03:44:51.000Z",
    "committer_email": null,
    "committer_name": "devcloud_codehub_l00314597_01",
    "created_at": "2021-09-26T03:44:51.000Z",
    "id": "85a0a9d5c6e43bc9c3e443ac01f789e24eeef02b",
    "message": "some commit message",
    "parent_ids": [
      "5c114bb316dff4d4a046e09a5c44c816f2433140"
    ],
    "short_id": "85a0a9d5",
    "stats": {
      "additions": 1,
      "deletions": 0,
      "total": 1
    },
    "title": "some commit message"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
