# ListCommitDiscussions

This API is used to obtain the list of review comments for a single commit on a code page.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/commits/{{sha}}/discussions`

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
  --sha
    required    string    path    **Definition**
    Commit ID.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --sort
    optional    string    query    **Definition**
    Sort review comments.
    - asc: results are returned in the order they were created, from oldest to newest
    - desc: results are returned in the order they were created, from newest to oldest
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1,
    "sha": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListCommitDiscussions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "a_mode": 0,
    "added_lines": 1,
    "archived": false,
    "b_mode": 100644,
    "commit_id": "c83350b89ac89633165814797d356e25d3f5b857",
    "deleted_file": false,
    "diff_file": "@@ -00 +10 @@\\n+233232\\n",
    "id": "e9d749e5605aa14c1a1d08d98a27c720be840a91",
    "individual_note": false,
    "new_file": true,
    "noteable_type": "Commit",
    "notes": [
      {
        "archived": false,
        "author": {
          "avatar_url": null,
          "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
          "id": 21820,
          "name": "tr8",
          "name_cn": "tr8",
          "nick_name": "example_name",
          "state": "active",
          "tenant_name": "example_name",
          "username": "ac105e52a4764a4c8f29b306508f016d",
          "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
        },
        "body": "test",
        "commit_id": "c83350b89ac89633165814797d356e25d3f5b857",
        "created_at": "2025-08-07T16:08:14+08:00",
        "diff": "@@ -00 +10 @@\\n+233232\\n",
        "diff_file": 232,
        "discussion_id": "e9d749e5605aa14c1a1d08d98a27c720be840a91",
        "from_robot": true,
        "id": 2112075950,
        "is_reply": false,
        "moderation_result": true,
        "moderation_status": 0,
        "moderation_time": 1754554094038,
        "noteable_type": "Commit",
        "position": {
          "base_sha": "51077424e80441d99c0acbac7d8f5fd91392b3d0",
          "head_sha": "c83350b89ac89633165814797d356e25d3f5b857",
          "is_left": false,
          "new_line": 1,
          "new_path": 232,
          "old_path": 232,
          "position_type": "text",
          "start_sha": "51077424e80441d99c0acbac7d8f5fd91392b3d0"
        },
        "proposer": {
          "avatar_url": null,
          "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
          "id": 21820,
          "name": "tr8",
          "name_cn": "tr8",
          "nick_name": "example_name",
          "state": "active",
          "tenant_name": "example_name",
          "username": "ac105e52a4764a4c8f29b306508f016d",
          "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
        },
        "resolvable": true,
        "resolved": false,
        "review_categories_cn": null,
        "review_categories_en": null,
        "severity": "suggestion",
        "severity_cn": "Suggestions",
        "severity_en": "Suggestion",
        "system": false,
        "type": "DiffNote",
        "updated_at": "2025-08-07T16:08:14+08:00"
      }
    ],
    "proposer": {
      "avatar_url": null,
      "email": "ac105e52a4764a4c8f29b306508f016d@example.com",
      "id": 21820,
      "name": "tr8",
      "name_cn": "tr8",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "ac105e52a4764a4c8f29b306508f016d",
      "web_url": "https://example.com/ac105e52a4764a4c8f29b306508f016d"
    },
    "removed_lines": 0,
    "repository_full_path": "63f8d09cf49448879c96ca2c2b38f139/1/33333",
    "repository_id": 2111987241,
    "resolved": false,
    "review_categories_cn": null,
    "review_categories_en": null,
    "severity": "suggestion",
    "severity_cn": "Suggestions",
    "severity_en": "Suggestion"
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
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
