# ShowSingleCommit

Gets a specific commit identified by a commit id or the name of a branch or tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{repo_id}}/repository/commits/{{sha}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repo_id
    required    integer    path    Warehouse Short ID
  --sha
    required    string    path    Commit ID, which is the branch name or tag name of the repository.
  --stats
    optional    boolean    query    Including submission statistics. The default value is true.
```

## Examples

```bash
hcloud CodeArtsRepo ShowSingleCommit/v3 --cli-profile=profileName --repo_id=1 --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  result.last_pipeline.id
    integer    Pipeline ID
  result.last_pipeline.sha
    string    Submit the corresponding SHA ID.
  result.last_pipeline.ref
    string    Branch Name
  result.last_pipeline.status
    string    Pipeline status.
  result.last_pipeline.web_url
    string    Pipeline URL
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
    "last_pipeline": {
      "id": 292811,
      "ref": "master",
      "sha": "2202af08836f0afd762d1b151d15ac510b974bdf",
      "status": "running",
      "web_url": "https://codehub.devcloud.cn-north-208.ulanqab.huawei.com/Pipeline_Beta_sdcs00001/202107171926/pipelines/292811"
    },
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
