# ShowCommit

This API is used to obtain specific commit information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commits`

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
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
  --show_code_changes
    optional    boolean    query    **Definition**
    Whether to include code change information.
    **Range**
    - true: yes.
    - false: no.
  --stats
    optional    boolean    query    **Definition**
    Whether to include status information.
    **Range**
    - true: yes.
    - false: no.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowCommit/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowCommit/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "sha": "value",
    "show_code_changes": true,
    "stats": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowCommit/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "author_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "author_email": "example@example.com",
  "author_name": "example",
  "authored_date": "2025-01-22T02:56:21Z",
  "code_changes": null,
  "committed_date": "2025-01-22T02:56:21Z",
  "committer_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "committer_email": "example@example.com",
  "committer_name": "example",
  "created_at": "2025-01-22T02:56:21Z",
  "gpg_nick_name": null,
  "gpg_primary_key_id": null,
  "gpg_tenant_name": null,
  "gpg_user_name": null,
  "id": "d9586a73454ecceb12a53800c293174d601bd4e1",
  "last_pipeline": null,
  "merge_request": null,
  "message": "1234test",
  "name": null,
  "nick_name": "test",
  "open_gpg_verified": null,
  "parent_ids": [
    "ce25367f2d97093130bc7822ef48d1bb5bd18d86"
  ],
  "project_id": 2112029050,
  "relate_url": null,
  "short_id": "131ef0cb",
  "stats": {
    "additions": 0,
    "deletions": 0,
    "total": 0
  },
  "status": null,
  "tenant_name": "test",
  "title": "1234test",
  "user_name": "test",
  "verification_status": 0
}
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
