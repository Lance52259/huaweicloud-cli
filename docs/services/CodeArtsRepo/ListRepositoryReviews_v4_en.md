# ListRepositoryReviews

This API is used to obtain a repository review list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/reviews`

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
  --noteable_type
    required    string    query    **Definition**
    Comment type.
    **Range**
    - Commit: indicates commit.
    - MergeRequest: indicates MR.
  --assignee_id
    optional    integer    query    **Definition**
    Review comment assignee ID.
  --end_date
    optional    string    query    **Definition**
    End date.
  --include_reply
    optional    boolean    query    **Definition**
    Whether to include replies.
    **Range**
    - true: yes.
    - false: no.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --only_count
    optional    boolean    query    **Definition**:
    Whether to return only results containing the commit count and difference count.
    **Value range**:
    - true: return only results containing the commit count and difference count.
    - false: return result information according to the compare_view parameter.
  --order_by
    optional    string    query    **Definition**
    Sorting method.
    **Range**
    - created: creation time.
    - updated: update time.
  --proposer_id
    optional    integer    query    **Definition**
    ID of a reviewer who gives review comments.
  --review_categories
    optional    string    query    **Definition**
    Types of searched review comments.
    **Range**
    1–200 characters.
  --review_modules
    optional    string    query    **Definition**
    Modules of searched review comments.
    **Range**
    1–200 characters.
  --search
    optional    string    query    **Definition**
    Query comment content.
  --severity
    optional    string    query    **Definition**
    Review comment severity.
  --sort
    optional    string    query    **Definition**
    Sort review comments.
    - asc: results are returned in the order they were created, from oldest to newest
    - desc: results are returned in the order they were created, from newest to oldest
  --start_date
    optional    string    query    **Definition**
    Start date.
  --target_branch
    optional    string    query    **Definition**
    Target branch name.
    **Range**
    1–2,000 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "assignee_id": 1,
    "end_date": "value",
    "include_reply": true,
    "limit": 1,
    "noteable_type": "value",
    "offset": 1,
    "only_count": true,
    "order_by": "value",
    "proposer_id": 1,
    "review_categories": "value",
    "review_modules": "value",
    "search": "value",
    "severity": "value",
    "sort": "value",
    "start_date": "value",
    "target_branch": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryReviews/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "assignee": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "author": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "created_at": "2025-06-19T21:56:37+08:00",
    "discussion_id": "ba3daf3922c7fa2f7adebff2457d40aaced95d00",
    "is_reply": false,
    "link": "https://example.com/********/2111987241/37/mergedetail?source=dev\u0026target=0319-test",
    "merge_request_id": 72447,
    "merge_request_iid": 37,
    "merge_request_state": "opened",
    "merge_request_title": "mr_title",
    "moderation_result": null,
    "moderation_status": null,
    "moderation_time": null,
    "note": "test",
    "proposer": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "repository_id": 2111987241,
    "repository_path": "4f96a4f00f17466bab756a2379236c85/mr_test",
    "resolved": false,
    "resolved_at": null,
    "resolved_by": null,
    "review_categories": "realize",
    "review_categories_cn": "Algorithm implementation",
    "review_categories_en": "Algorithm",
    "review_modules": 789,
    "reviewer": {
      "avatar_path": null,
      "avatar_url": null,
      "email": "liujian@example.com",
      "error_message": null,
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "service_license_status": null,
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "severity": "suggestion",
    "severity_cn": "Suggestion",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
