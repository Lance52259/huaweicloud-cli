# CreateBranch

This API is used to create a branch.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/repository/branches`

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
  --branch
    required    string    body    **Definition**
    Branch name.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  --ref
    required    string    body    **Definition**
    Name of the branch to be based on.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  --description
    optional    string    body    **Definition**
    Branch description.
    **Constraints**
    None.
    **Range**
    1–2,000 characters.
    **Default Value**
    N/A.
  --related_ids.[N]
    optional    array<string>    body    **Definition**
    Associated work item list.
    **Constraints**
    None.
    **Range**
    None.
    **Default Value**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateBranch/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateBranch/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch": "value",
    "description": "value",
    "ref": "value",
    "related_ids": [
      {}
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "can_delete": null,
  "can_download": null,
  "can_push": null,
  "can_read": null,
  "commit": {
    "author_avatar_url": null,
    "author_email": "****",
    "author_name": "****",
    "authored_date": "2025-06-27T01:52:33Z",
    "committed_date": "2025-06-27T01:52:33Z",
    "committer_avatar_url": null,
    "committer_email": "****",
    "committer_name": "****",
    "created_at": "2025-06-27T01:52:33Z",
    "gpg_nick_name": null,
    "gpg_primary_key_id": null,
    "gpg_tenant_name": null,
    "gpg_user_name": null,
    "id": "****",
    "message": "****",
    "name": null,
    "nick_name": null,
    "open_gpg_verified": null,
    "parent_ids": [
      "6ac4a7f56d28c9b76d3a7210608f496c519058be"
    ],
    "relate_url": null,
    "short_id": "****",
    "tenant_name": null,
    "title": "Update ere",
    "user_name": null,
    "verification_status": null
  },
  "create_source": "master",
  "create_source_exists": true,
  "created_at": "2025-07-18T11:24:46+08:00",
  "creator": {
    "avatar_path": null,
    "avatar_url": "",
    "email": "****",
    "error_message": null,
    "id": "****",
    "name": "****",
    "name_cn": "****",
    "nick_name": "****",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "****",
    "username": "****",
    "web_url": "https://example.com/****"
  },
  "default": false,
  "description": "****",
  "diverging_commit_counts": {
    "ahead": 0,
    "behind": 0
  },
  "latest_pipeline": null,
  "merged": false,
  "name": "b6",
  "opened_mr_count": 0,
  "protected": false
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
