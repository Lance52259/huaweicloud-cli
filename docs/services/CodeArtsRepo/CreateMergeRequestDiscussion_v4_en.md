# CreateMergeRequestDiscussion

This API is used to create merge request review comments.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/discussions`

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
  --body
    required    string    body    **Definition**
    Comment content.
  --assignee_id
    optional    string    body    **Definition**
    Review comment assignee ID.
  --line_types
    optional    string    body    **Definition**
    Review comment line type (required for code line comments).
  --position.base_sha
    optional    string    body    **Definition**
    Basic SHA value.
  --position.head_sha
    optional    string    body    **Definition**
    Latest SHA value.
  --position.new_line
    optional    integer    body    **Definition**
    New file line No.
  --position.new_path
    optional    string    body    **Definition**
    New file path.
  --position.old_line
    optional    integer    body    **Definition**
    Old file line No.
  --position.old_path
    optional    string    body    **Definition**
    Old file path.
  --position.position_type
    optional    string    body    **Definition**
    File type.
  --position.start_sha
    optional    string    body    **Definition**
    Start SHA value.
  --proposer_id
    optional    string    body    **Definition**
    Reviewer.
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

Run `hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assignee_id": "string",
    "body": "string",
    "line_types": "new",
    "position": {
      "base_sha": "string",
      "head_sha": "string",
      "new_line": 0,
      "new_path": "string",
      "old_line": 0,
      "old_path": "string",
      "position_type": "string",
      "start_sha": "string"
    },
    "proposer_id": "string",
    "review_categories": "string",
    "review_modules": "string",
    "severity": "suggestion"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    **Definition**
    Review comment ID, which is shared by the main comment and replies.
  individual_note
    boolean    **Definition**
    Personal review comments (no need to be resolved).
  notes.[N].id
    integer    **Definition**
    Comment ID, which is not shared by the main comment and replies.
  notes.[N].type
    string    **Definition**: 
    Comment type.
    **Range**:
    - **DiscussionNote**: comment on the associated code line to be resolved
    - **DiffNote**: general
  notes.[N].body
    string    **Definition**
    Comment content.
  notes.[N].author.id
    integer    **Definition**
    User ID.
  notes.[N].author.name
    string    **Definition**
    Username.
  notes.[N].author.username
    string    **Definition**
    Username.
  notes.[N].author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  notes.[N].author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  notes.[N].author.avatar_url
    string    User profile picture URL
  notes.[N].author.avatar_path
    string    User profile picture path
  notes.[N].author.email
    string    User email
  notes.[N].author.name_cn
    string    Username (CN)
  notes.[N].author.web_url
    string    User homepage
  notes.[N].author.nick_name
    string    User alias
  notes.[N].author.tenant_name
    string    Tenant name
  notes.[N].author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  notes.[N].created_at
    string    **Definition**
    Creation time.
  notes.[N].updated_at
    string    **Definition**
    Update time.
  notes.[N].system
    boolean    **Definition**
    Added by the system or not.
  notes.[N].noteable_id
    integer    **Definition**
    MR ID or issue ID.
  notes.[N].noteable_type
    string    **Definition**:
    Comment type
    **Value range**:
    - MergeRequest: review comments submitted in a merge request
    - Commit: review comments submitted on a code page or commit record
  notes.[N].commit_id
    string    **Definition**
    Commit record ID. (The value of **commit_id** of the comment from the merge request is **null**. **commit_id** of the comment from the commit has a value.)
    **Constraints**
    N/A
    **Range**
    SHA-1 string that contains 40 characters.
    **Default Value**
    N/A
  notes.[N].resolvable
    boolean    **Definition**
    Whether need to be resolved.
  notes.[N].is_reply
    boolean    **Definition**
    Reply or not.
  notes.[N].resolved_by.id
    integer    **Definition**
    User ID.
  notes.[N].resolved_by.name
    string    **Definition**
    Username.
  notes.[N].resolved_by.username
    string    **Definition**
    Username.
  notes.[N].resolved_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  notes.[N].resolved_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  notes.[N].resolved_by.avatar_url
    string    User profile picture URL
  notes.[N].resolved_by.avatar_path
    string    User profile picture path
  notes.[N].resolved_by.email
    string    User email
  notes.[N].resolved_by.name_cn
    string    Username (CN)
  notes.[N].resolved_by.web_url
    string    User homepage
  notes.[N].resolved_by.nick_name
    string    User alias
  notes.[N].resolved_by.tenant_name
    string    Tenant name
  notes.[N].resolved_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  notes.[N].noteable_iid
    integer    **Definition**
    MR IID or issue IID.
  notes.[N].discussion_id
    string    **Definition**
    Review comment ID, which is shared by the main comment and replies.
  notes.[N].repository
    string    **Definition**
    Repository path.
  notes.[N].diff_file
    string    **Definition**
    Name of the file that contains the associated code lines.
  notes.[N].diff
    string    **Definition**
    Code snippet associated with the lines of code.
  notes.[N].archived
    boolean    **Definition**
    Archived or not.
  notes.[N].review_categories
    string    **Definition**
    Comment type key.
  notes.[N].review_categories_cn
    string    **Definition**
    Comment type name (CN).
  notes.[N].review_categories_en
    string    **Definition**
    MR version information.
  notes.[N].review_modules
    string    **Definition**
    MR version information.
  notes.[N].severity
    string    **Definition**
    Severity key.
  notes.[N].severity_cn
    string    **Definition**
    Severity (CN).
    **Constraints**
    - Suggestion
    - Minor
    - Major
    - Critical
  notes.[N].severity_en
    string    **Definition**
    Severity.
  notes.[N].file_path
    string    **Definition**
    File path (deprecated).
  notes.[N].line
    string    **Definition**
    Line number (deprecated).
  notes.[N].assignee.id
    integer    **Definition**
    User ID.
  notes.[N].assignee.name
    string    **Definition**
    Username.
  notes.[N].assignee.username
    string    **Definition**
    Username.
  notes.[N].assignee.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  notes.[N].assignee.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  notes.[N].assignee.avatar_url
    string    User profile picture URL
  notes.[N].assignee.avatar_path
    string    User profile picture path
  notes.[N].assignee.email
    string    User email
  notes.[N].assignee.name_cn
    string    Username (CN)
  notes.[N].assignee.web_url
    string    User homepage
  notes.[N].assignee.nick_name
    string    User alias
  notes.[N].assignee.tenant_name
    string    Tenant name
  notes.[N].assignee.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  notes.[N].proposer.id
    integer    **Definition**
    User ID.
  notes.[N].proposer.name
    string    **Definition**
    Username.
  notes.[N].proposer.username
    string    **Definition**
    Username.
  notes.[N].proposer.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  notes.[N].proposer.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  notes.[N].proposer.avatar_url
    string    User profile picture URL
  notes.[N].proposer.avatar_path
    string    User profile picture path
  notes.[N].proposer.email
    string    User email
  notes.[N].proposer.name_cn
    string    Username (CN)
  notes.[N].proposer.web_url
    string    User homepage
  notes.[N].proposer.nick_name
    string    User alias
  notes.[N].proposer.tenant_name
    string    Tenant name
  notes.[N].proposer.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  notes.[N].position.base_sha
    string    **Definition**
    Basic SHA value.
  notes.[N].position.start_sha
    string    **Definition**
    Start SHA value.
  notes.[N].position.head_sha
    string    **Definition**
    Latest SHA value.
  notes.[N].position.old_path
    string    **Definition**
    Old file path.
  notes.[N].position.new_path
    string    **Definition**
    New file path.
  notes.[N].position.position_type
    string    **Definition**
    File type.
  notes.[N].position.old_line
    integer    **Definition**
    Old file line No.
  notes.[N].position.new_line
    integer    **Definition**
    New file line No.
  notes.[N].resolved
    boolean    **Definition**
    Resolved or not.
  notes.[N].is_outdated
    boolean    **Definition**
    Expired or not.
  notes.[N].from_robot
    boolean    **Definition**
    Provided by the AI tool or not.
  notes.[N].moderation_result
    boolean    **Definition**
    Content approving result.
  notes.[N].moderation_time
    integer    **Definition**
    Content approving time.
  notes.[N].moderation_status
    integer    **Definition**
    Content approving status.
  repository_id
    integer    **Definition**
    Repository ID.
  noteable_type
    string    **Definition**:
    Comment type
    **Value range**:
    - MergeRequest: review comments submitted under a merge request
    - Commit: review comments submitted under a code page or commit record
  commit_id
    string    **Definition**
    Commit record ID.
  repository_full_path
    string    **Definition**
    Repository path.
  a_mode
    string    **Definition**
    Old permission for the file (default value: 100644).
  b_mode
    string    **Definition**
    New permission for the file (default value: 100644)
  deleted_file
    boolean    **Definition**
    Deleted file or not.
  new_file
    boolean    **Definition**
    New file or not.
  resolved
    boolean    **Definition**
    Resolved or not.
  archived
    boolean    **Definition**
    Archived or not.
  review_categories
    string    **Definition**
    Comment type key.
  review_categories_cn
    string    **Definition**
    Comment type (CN).
  review_categories_en
    string    **Definition**
    Comment type.
  review_modules
    string    **Definition**
    Comment module.
  severity
    string    **Definition**:
    Severity key
    **Value range**:
    - suggestion: suggestion
    - minor: minor
    - major: major
    - fatal: fatal
  severity_cn
    string    **Definition**:
    Severity (CN)
    **Value range**:
    - Suggestion
    - Minor
    - Major
    - Critical
  severity_en
    string    **Definition**:
    Severity (EN)
    **Value range**:
    - Suggestion: suggestion
    - Minor: minor
    - major: major
    - fatal: fatal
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
  merge_request_version_params.diff_id
    integer    **Definition**
    Version ID (composed of the MR ID and SHA value).
  merge_request_version_params.start_sha
    string    **Definition**
    Start SHA value.
  merge_request_version_params.commit_id
    string    **Definition**
    Commit record ID.
  diff_file
    string    **Definition**
    Code snippets with review comments on the change request (CR) page.
  added_lines
    integer    **Definition**
    Number of new lines in the file that contains review comments.
  removed_lines
    integer    **Definition**
    Number of deleted lines in the file that contains review comments.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "a_mode": 100644,
  "added_lines": 1,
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
  "b_mode": 100644,
  "deleted_file": false,
  "diff_file": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
  "id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
  "individual_note": false,
  "merge_request_version_params": {},
  "new_file": false,
  "noteable_type": "MergeRequest",
  "notes": [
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
      "severity_cn": "Suggestion",
      "severity_en": "Suggestion",
      "system": false,
      "type": "DiffNote",
      "updated_at": "2025-01-06T14:54:43+08:00"
    }
  ],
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
  "removed_lines": 1,
  "repository_full_path": "07c8683c4bb0445393c5eab0ea354003/mr_test",
  "repository_id": 2663641,
  "resolved": false,
  "review_categories_cn": null,
  "review_categories_en": null,
  "severity": "suggestion",
  "severity_cn": "Suggestion",
  "severity_en": "Suggestion"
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
