# UpdateMergeRequestDiscussion

This API is used to update merge request review comments.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/discussions/{{discussion_id}}/notes/{{note_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --discussion_id
    required    string    path    **Definition**
    Review comment ID, which is shared by the main comment and replies.
    **Range**
    String length: 40 characters.
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --note_id
    required    integer    path    **Definition**
    Comment ID, which is not shared by the main comment and replies.
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --assignee_id
    optional    string    body    **Definition**
    Review comment assignee ID.
  --body
    optional    string    body    **Definition**
    Comment content.
  --proposer_id
    optional    string    body    **Definition**
    ID of a reviewer who gives review comments.
  --resolved
    optional    boolean    body    **Definition**
    Resolve or cancel a review comment. (Only this parameter needs to be transferred when needed.)
  --review_categories
    optional    string    body    **Definition**
    Review comment type.
  --review_modules
    optional    string    body    **Definition**
    Review comment module.
  --severity
    optional    string    body    **Definition**
    Review comment severity.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateMergeRequestDiscussion/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateMergeRequestDiscussion/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assignee_id": "string",
    "body": "string",
    "proposer_id": "string",
    "resolved": true,
    "review_categories": "string",
    "review_modules": "string",
    "severity": "suggestion"
  },
  "path": {
    "discussion_id": "value",
    "merge_request_iid": 1,
    "note_id": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateMergeRequestDiscussion/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Comment ID, which is not shared by the main comment and replies.
  type
    string    **Definition**: 
    Comment type.
    **Range**:
    - **DiscussionNote**: comment on the associated code line to be resolved
    - **DiffNote**: general
  body
    string    **Definition**
    Comment content.
  author.id
    integer    **Definition**
    User ID.
  author.name
    string    **Definition**
    Username.
  author.username
    string    **Definition**
    Username.
  author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  author.avatar_url
    string    User profile picture URL
  author.avatar_path
    string    User profile picture path
  author.email
    string    User email
  author.name_cn
    string    Username (CN)
  author.web_url
    string    User homepage
  author.nick_name
    string    User alias
  author.tenant_name
    string    Tenant name
  author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  created_at
    string    **Definition**
    Creation time.
  updated_at
    string    **Definition**
    Update time.
  system
    boolean    **Definition**
    Added by the system or not.
  noteable_id
    integer    **Definition**
    MR ID or issue ID.
  noteable_type
    string    **Definition**:
    Comment type
    **Value range**:
    - MergeRequest: review comments submitted in a merge request
    - Commit: review comments submitted on a code page or commit record
  commit_id
    string    **Definition**
    Commit record ID. (The value of **commit_id** of the comment from the merge request is **null**. **commit_id** of the comment from the commit has a value.)
    **Constraints**
    N/A
    **Range**
    SHA-1 string that contains 40 characters.
    **Default Value**
    N/A
  resolvable
    boolean    **Definition**
    Whether need to be resolved.
  is_reply
    boolean    **Definition**
    Reply or not.
  resolved_by.id
    integer    **Definition**
    User ID.
  resolved_by.name
    string    **Definition**
    Username.
  resolved_by.username
    string    **Definition**
    Username.
  resolved_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  resolved_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  resolved_by.avatar_url
    string    User profile picture URL
  resolved_by.avatar_path
    string    User profile picture path
  resolved_by.email
    string    User email
  resolved_by.name_cn
    string    Username (CN)
  resolved_by.web_url
    string    User homepage
  resolved_by.nick_name
    string    User alias
  resolved_by.tenant_name
    string    Tenant name
  resolved_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  noteable_iid
    integer    **Definition**
    MR IID or issue IID.
  discussion_id
    string    **Definition**
    Review comment ID, which is shared by the main comment and replies.
  repository
    string    **Definition**
    Repository path.
  diff_file
    string    **Definition**
    Name of the file that contains the associated code lines.
  diff
    string    **Definition**
    Code snippet associated with the lines of code.
  archived
    boolean    **Definition**
    Archived or not.
  review_categories
    string    **Definition**
    Comment type key.
  review_categories_cn
    string    **Definition**
    Comment type name (CN).
  review_categories_en
    string    **Definition**
    MR version information.
  review_modules
    string    **Definition**
    MR version information.
  severity
    string    **Definition**
    Severity key.
  severity_cn
    string    **Definition**
    Severity (CN).
    **Constraints**
    - Suggestion
    - Minor
    - Major
    - Critical
  severity_en
    string    **Definition**
    Severity.
  file_path
    string    **Definition**
    File path (deprecated).
  line
    string    **Definition**
    Line number (deprecated).
  assignee.id
    integer    **Definition**
    User ID.
  assignee.name
    string    **Definition**
    Username.
  assignee.username
    string    **Definition**
    Username.
  assignee.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  assignee.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  assignee.avatar_url
    string    User profile picture URL
  assignee.avatar_path
    string    User profile picture path
  assignee.email
    string    User email
  assignee.name_cn
    string    Username (CN)
  assignee.web_url
    string    User homepage
  assignee.nick_name
    string    User alias
  assignee.tenant_name
    string    Tenant name
  assignee.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  proposer.id
    integer    **Definition**
    User ID.
  proposer.name
    string    **Definition**
    Username.
  proposer.username
    string    **Definition**
    Username.
  proposer.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  proposer.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  proposer.avatar_url
    string    User profile picture URL
  proposer.avatar_path
    string    User profile picture path
  proposer.email
    string    User email
  proposer.name_cn
    string    Username (CN)
  proposer.web_url
    string    User homepage
  proposer.nick_name
    string    User alias
  proposer.tenant_name
    string    Tenant name
  proposer.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  position.base_sha
    string    **Definition**
    Basic SHA value.
  position.start_sha
    string    **Definition**
    Start SHA value.
  position.head_sha
    string    **Definition**
    Latest SHA value.
  position.old_path
    string    **Definition**
    Old file path.
  position.new_path
    string    **Definition**
    New file path.
  position.position_type
    string    **Definition**
    File type.
  position.old_line
    integer    **Definition**
    Old file line No.
  position.new_line
    integer    **Definition**
    New file line No.
  resolved
    boolean    **Definition**
    Resolved or not.
  is_outdated
    boolean    **Definition**
    Expired or not.
  from_robot
    boolean    **Definition**
    Provided by the AI tool or not.
  moderation_result
    boolean    **Definition**
    Content approving result.
  moderation_time
    integer    **Definition**
    Content approving time.
  moderation_status
    integer    **Definition**
    Content approving status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "archived": false,
  "assignee": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "author": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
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
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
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
  "severity_cn": "Suggestion",
  "severity_en": "Suggestion",
  "system": false,
  "type": "DiffNote",
  "updated_at": "2025-01-06T14:54:43+08:00"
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
