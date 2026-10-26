# ShowCommitsByRepoId

This API queries the submission of a branch of a warehouse based on the warehouse ID.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{repository_id}}/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Warehouse Primary Key ID
  --ref_name
    required    string    query    Branch or label name. The SHA format is supported.
  --author
    optional    string    query    Requester
  --begin_date
    optional    string    query    Submission start date, in the format of yyyy-MM-dd.
  --end_date
    optional    string    query    Submission end date, in the format of yyyy-MM-dd.
  --message
    optional    string    query    Details
  --page_index
    optional    integer    query    Pagination Index
  --page_size
    optional    integer    query    Number of records on each page.
  --path
    optional    string    query    Path
  --stat_format
    optional    string    query    Submitted file change details (excluding diff)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author": "value",
    "begin_date": "value",
    "end_date": "value",
    "message": "value",
    "page_index": 1,
    "page_size": 1,
    "path": "value",
    "ref_name": "value",
    "stat_format": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.commits.[N].author_email
    string    Author Email
  result.commits.[N].author_name
    string    Author
  result.commits.[N].authored_date
    string    Author Submission Time
  result.commits.[N].committed_date
    string    Submitted
  result.commits.[N].committer_email
    string    Submit Author Email
  result.commits.[N].committer_name
    string    Requester
  result.commits.[N].format
    object    Details about the file change. The format is determined by the stat_format parameter.
  result.commits.[N].id
    string    Submit the corresponding SHA ID.
  result.commits.[N].message
    string    Submitted Information
  result.commits.[N].parent_ids.[N]
    array<string>    Parent Submission ID
  result.total
    integer    Total Submitted
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "commits": [
      {
        "author_email": "a618e34bd5704be3ae3395dfede06041@huawei.com",
        "author_name": "devcloud_codehub_l00314597_01",
        "authored_date": null,
        "committed_date": "2019-10-15 09:40:29",
        "committer_email": "a618e34bd5704be3ae3395dfede06041@huawei.com",
        "committer_name": "devcloud_codehub_l00314597_01",
        "id": "a27fafa7d8da2dd55f691bef989226d22f50d8ce",
        "message": "Initial commit",
        "parent_ids": []
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
