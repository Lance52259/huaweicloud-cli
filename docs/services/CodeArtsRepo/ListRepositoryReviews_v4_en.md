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

Successful response (HTTP 200) fields:

```text
  [N].assignee.id
    integer    **Definition**
    User ID.
  [N].assignee.name
    string    **Definition**
    Username.
  [N].assignee.username
    string    **Definition**
    Username.
  [N].assignee.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].assignee.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].assignee.avatar_url
    string    User profile picture URL
  [N].assignee.avatar_path
    string    User profile picture path
  [N].assignee.email
    string    User email
  [N].assignee.name_cn
    string    Username (CN)
  [N].assignee.web_url
    string    User homepage
  [N].assignee.nick_name
    string    User alias
  [N].assignee.tenant_name
    string    Tenant name
  [N].assignee.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].author.id
    integer    **Definition**
    User ID.
  [N].author.name
    string    **Definition**
    Username.
  [N].author.username
    string    **Definition**
    Username.
  [N].author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].author.avatar_url
    string    User profile picture URL
  [N].author.avatar_path
    string    User profile picture path
  [N].author.email
    string    User email
  [N].author.name_cn
    string    Username (CN)
  [N].author.web_url
    string    User homepage
  [N].author.nick_name
    string    User alias
  [N].author.tenant_name
    string    Tenant name
  [N].author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].note
    string    **Definition**
    Comment content.
  [N].created_at
    string    **Definition**
    Creation time.
  [N].is_reply
    boolean    **Definition**
    Reply or not.
  [N].resolved_by.id
    integer    **Definition**
    User ID.
  [N].resolved_by.name
    string    **Definition**
    Username.
  [N].resolved_by.username
    string    **Definition**
    Username.
  [N].resolved_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].resolved_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].resolved_by.avatar_url
    string    User profile picture URL
  [N].resolved_by.avatar_path
    string    User profile picture path
  [N].resolved_by.email
    string    User email
  [N].resolved_by.name_cn
    string    Username (CN)
  [N].resolved_by.web_url
    string    User homepage
  [N].resolved_by.nick_name
    string    User alias
  [N].resolved_by.tenant_name
    string    Tenant name
  [N].resolved_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].discussion_id
    string    **Definition**
    Review comment ID, which is shared by the main comment and replies.
  [N].repository_path
    string    **Definition**
    Repository path.
  [N].repository_id
    integer    **Definition**
    Repository ID.
  [N].review_categories
    string    **Definition**
    Comment type key.
  [N].review_categories_cn
    string    **Definition**
    Comment type (CN).
  [N].review_categories_en
    string    **Definition**
    Comment type.
  [N].review_modules
    string    **Definition**
    Review comment module.
  [N].severity
    string    **Definition**
    Severity key.
  [N].severity_cn
    string    **Definition**
    Severity (CN).
    **Constraints**
    - Suggestion
    - Minor
    - Major
    - Critical
  [N].severity_en
    string    **Definition**
    Severity.
  [N].proposer.id
    integer    **Definition**
    User ID.
  [N].proposer.name
    string    **Definition**
    Username.
  [N].proposer.username
    string    **Definition**
    Username.
  [N].proposer.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].proposer.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].proposer.avatar_url
    string    User profile picture URL
  [N].proposer.avatar_path
    string    User profile picture path
  [N].proposer.email
    string    User email
  [N].proposer.name_cn
    string    Username (CN)
  [N].proposer.web_url
    string    User homepage
  [N].proposer.nick_name
    string    User alias
  [N].proposer.tenant_name
    string    Tenant name
  [N].proposer.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].reviewer.id
    integer    **Definition**
    User ID.
  [N].reviewer.name
    string    **Definition**
    Username.
  [N].reviewer.username
    string    **Definition**
    Username.
  [N].reviewer.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].reviewer.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].reviewer.avatar_url
    string    User profile picture URL
  [N].reviewer.avatar_path
    string    User profile picture path
  [N].reviewer.email
    string    User email
  [N].reviewer.name_cn
    string    Username (CN)
  [N].reviewer.web_url
    string    User homepage
  [N].reviewer.nick_name
    string    User alias
  [N].reviewer.tenant_name
    string    Tenant name
  [N].reviewer.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].resolved
    boolean    **Definition**
    Resolved or not.
  [N].resolved_at
    string    **Definition**
    Resolution time.
  [N].link
    string    **Definition**
    MR or commit link.
  [N].moderation_result
    boolean    **Definition**
    Content approving result.
  [N].moderation_time
    integer    **Definition**
    Content approving time.
  [N].moderation_status
    integer    **Definition**
    Content approving status.
  [N].merge_request_id
    integer    **Definition**
    MR ID. (Returned when noteable_type=MergeRequest.)
  [N].merge_request_iid
    integer    **Definition**
    MR IID. (Returned when noteable_type=MergeRequest.)
  [N].merge_request_title
    string    **Definition**
    MR title. (Returned when noteable_type=MergeRequest.)
  [N].merge_request_state
    string    **Definition**
    MR status. (Returned when noteable_type=MergeRequest.)
  [N].commit_id
    string    **Definition**
    Commit ID (returned when noteable_type=Commit).
```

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
