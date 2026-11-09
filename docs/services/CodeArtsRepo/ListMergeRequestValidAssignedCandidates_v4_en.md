# ListMergeRequestValidAssignedCandidates

This API is used to obtain repository approvers or mergers.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/assignee-candidates`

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
  --target_branch
    required    string    query    **Definition**
    Target branch. Branch to which the code is to be merged when an MR is created.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --merge_request_iid
    optional    integer    query    **Definition**
    MR IID.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --only_developers
    optional    boolean    query    **Definition**
    **true**: Only developers are returned.
  --search
    optional    string    query    **Definition**
    Query keyword for fuzzy match, such as username, user alias, and tenant name.
  --search_by_name_list
    optional    string    query    **Definition**
    Match users in batches. You can transfer max. 50 usernames and nicknames at once, separating them with commas (,). Example: "zhangsan, lisi, wangwu"
  --target_repository_id
    optional    string    query    **Definition**
    Target repository ID. Repository to which the code is to be merged when an MR is created.
  --view
    optional    string    query    **Definition**
    **approver**: Obtain the approver.
    **assignee**: Obtain the merger.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "merge_request_iid": 1,
    "offset": 1,
    "only_developers": true,
    "search": "value",
    "search_by_name_list": "value",
    "target_branch": "value",
    "target_repository_id": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    **Definition**
    MR review user details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "avatar_path": null,
    "email": "0e87c9d84a7f49e786f9ee4bfaaf1b0f@example.com",
    "error_message": null,
    "has_permission": true,
    "id": 23559,
    "is_committer": false,
    "is_verified": false,
    "name": "example_name/deploy_admin_trust",
    "name_cn": "example_name/deploy_admin_trust",
    "nick_name": null,
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "0e87c9d84a7f49e786f9ee4bfaaf1b0f",
    "web_url": "https://example.com/0e87c9d84a7f49e786f9ee4bfaaf1b0f"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
