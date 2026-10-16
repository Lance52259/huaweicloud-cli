# ListCommitStatistics

Obtains the last submission statistics of the warehouse.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_id}}/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    string    path    Primary key ID of a warehouse.
  --branch_name
    required    string    query    Branch Name
```

## Examples

```bash
hcloud CodeArtsRepo ListCommitStatistics/v3 --cli-profile=profileName --repository_id=value --branch_name=value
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
  result.all_branch_commits_count
    integer    Total Warehouse Submission Times
  result.codelines.[N].additions
    integer    Add code lines every day.
  result.codelines.[N].date
    string    Date
  result.codelines.[N].deletions
    integer    Deleting Code Lines Every Day
  result.count
    integer    Total Submission Times of the Corresponding Branch Warehouse
  result.event.branch
    string    Branch Name
  result.event.created_at
    string    Time when warehouse statistics are created.
  result.event.date
    string    Date when warehouse statistics are collected.
  result.event.id
    integer    ID of a warehouse statistics event.
  result.event.project_id
    integer    Specifies the repository ID.
  result.event.status
    string    Status of warehouse statistics: waiting for statistics collection, waiting for statistics collection, active statistics collection, and finish statistics collection.
  result.event.updated_at
    string    Time when warehouse statistics are updated.
  result.event.user_id
    integer    Specifies the user ID.
  result.statistics.[N].add_lines
    integer    Add Code Line
  result.statistics.[N].branch
    string    Branch Name
  result.statistics.[N].commit_count
    integer    Number of the commit times
  result.statistics.[N].created_at
    string    Time when warehouse statistics are created.
  result.statistics.[N].delete_lines
    integer    Deleting Code Lines
  result.statistics.[N].id
    integer    Warehouse Statistics Record ID
  result.statistics.[N].project_id
    integer    Specifies the repository ID.
  result.statistics.[N].updated_at
    string    Time when warehouse statistics are updated.
  result.statistics.[N].user_name
    string    User Name
  result.total
    integer    Warehouse Statistics Times
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "all_branch_commits_count": 1,
    "codelines": {
      "additions": 0,
      "date": "20191015",
      "deletions": 0
    },
    "count": 1,
    "event": null,
    "statistics": [],
    "total": 0
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
