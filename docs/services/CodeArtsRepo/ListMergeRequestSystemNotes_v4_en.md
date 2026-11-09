# ListMergeRequestSystemNotes

This API is used to obtain the merge request activities list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/system-notes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestSystemNotes/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    Comment ID, which is not shared by the main comment and replies.
  [N].type
    string    **Definition**: 
    Comment type.
    **Range**:
    - **DiscussionNote**: comment on the associated code line to be resolved
    - **DiffNote**: general
  [N].body
    string    **Definition**
    Comment content.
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
  [N].created_at
    string    **Definition**
    Creation time.
  [N].updated_at
    string    **Definition**
    Update time.
  [N].system
    boolean    **Definition**
    Added by the system or not.
  [N].noteable_id
    integer    **Definition**
    MR ID or issue ID.
  [N].noteable_type
    string    **Definition**:
    Comment type
    **Value range**:
    - MergeRequest: review comments submitted in a merge request
    - Commit: review comments submitted on a code page or commit record
  [N].commit_id
    string    **Definition**
    Commit record ID. (The value of **commit_id** of the comment from the merge request is **null**. **commit_id** of the comment from the commit has a value.)
    **Constraints**
    N/A
    **Range**
    SHA-1 string that contains 40 characters.
    **Default Value**
    N/A
  [N].resolvable
    boolean    **Definition**
    Whether need to be resolved.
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
  [N].noteable_iid
    integer    **Definition**
    MR IID or issue IID.
  [N].discussion_id
    string    **Definition**
    Review comment ID, which is shared by the main comment and replies.
  [N].repository
    string    **Definition**
    Repository path.
  [N].diff_file
    string    **Definition**
    Name of the file that contains the associated code lines.
  [N].diff
    string    **Definition**
    Code snippet associated with the lines of code.
  [N].archived
    boolean    **Definition**
    Archived or not.
  [N].review_categories
    string    **Definition**
    Comment type key.
  [N].review_categories_cn
    string    **Definition**
    Comment type name (CN).
  [N].review_categories_en
    string    **Definition**
    MR version information.
  [N].review_modules
    string    **Definition**
    MR version information.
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
  [N].file_path
    string    **Definition**
    File path (deprecated).
  [N].line
    string    **Definition**
    Line number (deprecated).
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
  [N].position.base_sha
    string    **Definition**
    Basic SHA value.
  [N].position.start_sha
    string    **Definition**
    Start SHA value.
  [N].position.head_sha
    string    **Definition**
    Latest SHA value.
  [N].position.old_path
    string    **Definition**
    Old file path.
  [N].position.new_path
    string    **Definition**
    New file path.
  [N].position.position_type
    string    **Definition**
    File type.
  [N].position.old_line
    integer    **Definition**
    Old file line No.
  [N].position.new_line
    integer    **Definition**
    New file line No.
  [N].resolved
    boolean    **Definition**
    Resolved or not.
  [N].is_outdated
    boolean    **Definition**
    Expired or not.
  [N].from_robot
    boolean    **Definition**
    Provided by the AI tool or not.
  [N].moderation_result
    boolean    **Definition**
    Content approving result.
  [N].moderation_time
    integer    **Definition**
    Content approving time.
  [N].moderation_status
    integer    **Definition**
    Content approving status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "archived": false,
    "assignee": {
      "avatar_url": null,
      "email": "7806db92698840d794a70e53e1295cb7@example.com",
      "id": 1130646,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "7806db92698840d794a70e53e1295cb7",
      "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
    },
    "author": {
      "avatar_url": null,
      "email": "7806db92698840d794a70e53e1295cb7@example.com",
      "id": 1130646,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "7806db92698840d794a70e53e1295cb7",
      "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
    },
    "body": "test",
    "commit_id": null,
    "created_at": "2025-01-06T14:54:43+08:00",
    "diff": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
    "diff_file": "README.md",
    "discussion_id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
    "from_robot": false,
    "id": 1399939,
    "is_outdated": false,
    "is_reply": false,
    "moderation_result": true,
    "moderation_status": 0,
    "moderation_time": 1736146483268,
    "noteable_id": 1242586,
    "noteable_iid": 1,
    "noteable_type": "MergeRequest",
    "position": {
      "base_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
      "head_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
      "new_line": 1,
      "new_path": "README.md",
      "old_path": "README.md",
      "position_type": "text",
      "start_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c"
    },
    "proposer": {
      "avatar_url": null,
      "email": "7806db92698840d794a70e53e1295cb7@example.com",
      "id": 1130646,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "7806db92698840d794a70e53e1295cb7",
      "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
    },
    "repository": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "resolvable": true,
    "resolved": false,
    "review_categories_cn": null,
    "review_categories_en": null,
    "severity": "suggestion",
    "severity_cn": "Suggestions",
    "severity_en": "Suggestion",
    "system": false,
    "type": "DiffNote",
    "updated_at": "2025-01-06T14:54:43+08:00"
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
