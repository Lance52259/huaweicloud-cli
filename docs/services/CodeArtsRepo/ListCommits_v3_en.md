# ListCommits

This interface is used to obtain submission information based on the repository short ID. The list of all commits in the path can be queried based on the file path.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{repo_id}}/repository/commits`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repo_id
    required    integer    path    Warehouse Short ID
  --all
    optional    boolean    query    Indicates whether to search for each submission in the warehouse.
  --page
    optional    integer    query    Page.
  --path
    optional    string    query    File path.
  --per_page
    optional    integer    query    Specifies the number of records on each page.
  --ref_name
    optional    string    query    Branch name or tag name of the repository. If this parameter is left blank, the default branch is queried.
  --since
    optional    string    query    Submitted on or after this date in the format of YYYY-MM-DDTHH:MM:SSZ
  --until
    optional    string    query    Submitted before or on this date in the format of YYYY-MM-DDTHH:MM:SSZ
  --with_stats
    optional    boolean    query    Whether statistics about each submission are added to the response
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListCommits/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListCommits/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repo_id": 1
  },
  "query": {
    "all": true,
    "page": 1,
    "path": "value",
    "per_page": 1,
    "ref_name": "value",
    "since": "value",
    "until": "value",
    "with_stats": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListCommits/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.[N].id
    string    Submit the corresponding SHA ID.
  result.[N].short_id
    string    Submit the corresponding short SHA ID.
  result.[N].title
    string    Submit Title
  result.[N].author_name
    string    Author
  result.[N].author_email
    string    Author Email
  result.[N].committer_name
    string    Requester
  result.[N].committer_email
    string    Submit Author Email
  result.[N].created_at
    string    Created
  result.[N].message
    string    Details
  result.[N].parent_ids.[N]
    array<string>    Parent Submission ID
  result.[N].committed_date
    string    Submitted
  result.[N].authored_date
    string    Author Submission Time
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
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
      "title": "some commit message"
    },
    {
      "author_email": null,
      "author_name": "devcloud_codehub_l00314597_01",
      "authored_date": null,
      "committed_date": "2021-08-26T12:02:58.000Z",
      "committer_email": null,
      "committer_name": "devcloud_codehub_l00314597_01",
      "created_at": "2021-08-26T12:02:58.000Z",
      "id": "5c114bb316dff4d4a046e09a5c44c816f2433140",
      "message": "Updating README.md",
      "parent_ids": [
        "646fc72bd87eb02e1e84bf3b82179c7f6d22c2c2"
      ],
      "short_id": "5c114bb3",
      "title": "Updating README.md"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
