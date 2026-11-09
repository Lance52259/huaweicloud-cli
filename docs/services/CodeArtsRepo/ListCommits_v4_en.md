# ListCommits

This API is used to view the commit list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commit-list`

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
  --author
    optional    string    query    Code author name
  --follow
    optional    boolean    query    If the value is true, the commit records before and after file movement and renaming can be traced.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --message
    optional    string    query    Commit message or commit ID
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by_date
    optional    boolean    query    Whether to sort by time in descending order
  --path
    optional    string    query    The file path
  --ref_name
    optional    string    query    Branch/Tag name
  --since
    optional    string    query    Start time (excluded)
  --until
    optional    string    query    End time (excluded)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListCommits/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListCommits/v4 --skeleton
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
    "follow": true,
    "limit": 1,
    "message": "value",
    "offset": 1,
    "order_by_date": true,
    "path": "value",
    "ref_name": "value",
    "since": "value",
    "until": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  commits.[N]
    array<object>    Commit information
  date_title.[N].day
    string    Time (day)
  date_title.[N].commits_count
    integer    Number of commits
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commits": [
    {
      "author_avatar_url": null,
      "author_email": null,
      "author_name": "****",
      "authored_date": "2025-06-27T01:52:33Z",
      "committed_date": "2025-06-27T01:52:33Z",
      "committer_avatar_url": null,
      "committer_email": null,
      "committer_name": "****",
      "created_at": "2025-06-27T01:52:33Z",
      "gpg_nick_name": null,
      "gpg_primary_key_id": "****",
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "97b70c9e6e****ba981d19feaad61135",
      "message": "xx",
      "name": "****",
      "nick_name": null,
      "open_gpg_verified": true,
      "parent_ids": [
        "assdf"
      ],
      "relate_url": [
        {
          "related_id": "related_id_e8a2e829628e",
          "related_url": "related_url_cadb457b1b14"
        }
      ],
      "short_id": "97b70c9e",
      "tenant_name": null,
      "title": "****",
      "user_name": null,
      "verification_status": 1
    }
  ],
  "date_title": [
    {
      "commits_count": 2,
      "day": "2025-06-27T00:00:00Z"
    },
    {
      "commits_count": 1,
      "day": "2025-06-25T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-24T00:00:00Z"
    },
    {
      "commits_count": 4,
      "day": "2025-06-23T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-21T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-09T00:00:00Z"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
