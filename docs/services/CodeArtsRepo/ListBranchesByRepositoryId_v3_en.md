# ListBranchesByRepositoryId

Obtaining the Repository Branch List

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_id}}/branches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Warehouse Short ID
  --match
    optional    string    query    Match Conditions
  --page
    optional    string    query    Indicates the page number.
  --per_page
    optional    string    query    Number of data records on each page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "match": "value",
    "page": "value",
    "per_page": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.branches.[N].commit.committed_date
    string    Submitted
  result.branches.[N].commit.committer_name
    string    Committed By
  result.branches.[N].commit.id
    string    Submission ID
  result.branches.[N].commit.message
    string    Details
  result.branches.[N].commit.short_id
    string    Submit Short ID
  result.branches.[N].commit.title
    string    Submit Title
  result.branches.[N].diverging_commit_counts.ahead
    number    Leading Submissions
  result.branches.[N].diverging_commit_counts.behind
    number    Number of Delayed Submissions
  result.branches.[N].name
    string    Branch Name
  result.total
    number    Total
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "branches": [
      {
        "commit": {
          "committed_date": "2021-12-06T09:24:50.000+08:00",
          "committer_name": "codehub_example",
          "id": "2912b8f2328e798f7d544272ffaebfccccb598ab",
          "message": "Initial commit",
          "short_id": "2912b8f2",
          "title": "Initial commit"
        },
        "diverging_commit_counts": {
          "ahead": 0,
          "behind": 0
        },
        "name": "master"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
