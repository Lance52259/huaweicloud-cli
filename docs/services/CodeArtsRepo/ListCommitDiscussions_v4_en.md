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

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**:
    Review comment ID, which is shared by the main comment and replies.
  [N].individual_note
    boolean    **Definition**:
    Personal review comments (no need to be resolved)
  [N].notes.[N].id
    integer    **Definition**:
    Comment ID, which is not shared by the main comment and replies
  [N].notes.[N].noteable_type
    string    **Definition**:
    Comment type
  [N].notes.[N].commit_id
    string    **Definition**:
    Commit record ID
  [N].notes.[N].discussion_id
    string    **Definition**:
    Review comment ID, which is shared by the main comment and replies
  [N].notes.[N].type
    string    **Definition**:
    Type (common comment, common comment to be resolved, and comment on the associated code line to be resolved.)
  [N].notes.[N].body
    string    **Definition**:
    Comment content
  [N].notes.[N].diff_file
    string    **Definition**:
    Name of the file that contains the associated code lines
  [N].notes.[N].diff
    string    **Definition**:
    Code snippet associated with the lines of code
  [N].notes.[N].author.id
    integer    **Definition**
    User ID.
  [N].notes.[N].author.name
    string    **Definition**
    Username.
  [N].notes.[N].author.username
    string    **Definition**
    Username.
  [N].notes.[N].author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].notes.[N].author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].notes.[N].author.avatar_url
    string    User profile picture URL
  [N].notes.[N].author.avatar_path
    string    User profile picture path
  [N].notes.[N].author.email
    string    User email
  [N].notes.[N].author.name_cn
    string    Username (CN)
  [N].notes.[N].author.web_url
    string    User homepage
  [N].notes.[N].author.nick_name
    string    User alias
  [N].notes.[N].author.tenant_name
    string    Tenant name
  [N].notes.[N].author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].notes.[N].created_at
    string    **Definition**:
    Creation time
  [N].notes.[N].updated_at
    string    **Definition**:
    Update time
  [N].notes.[N].system
    boolean    **Definition**:
    Added by the system or not
  [N].notes.[N].noteable_id
    integer    **Definition**:
    MR ID or issue ID
  [N].notes.[N].position.base_sha
    string    **Definition**
    Basic SHA value.
  [N].notes.[N].position.start_sha
    string    **Definition**
    Start SHA value.
  [N].notes.[N].position.head_sha
    string    **Definition**
    Latest SHA value.
  [N].notes.[N].position.old_path
    string    **Definition**
    Old file path.
  [N].notes.[N].position.new_path
    string    **Definition**
    New file path.
  [N].notes.[N].position.position_type
    string    **Definition**
    File type.
  [N].notes.[N].position.old_line
    integer    **Definition**
    Old file line No.
  [N].notes.[N].position.new_line
    integer    **Definition**
    New file line No.
  [N].notes.[N].resolvable
    boolean    **Definition**:
    Whether need to be resolved.
  [N].notes.[N].resolved
    boolean    **Definition**:
    Resolved or not
  [N].notes.[N].resolved_by.id
    integer    **Definition**
    User ID.
  [N].notes.[N].resolved_by.name
    string    **Definition**
    Username.
  [N].notes.[N].resolved_by.username
    string    **Definition**
    Username.
  [N].notes.[N].resolved_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].notes.[N].resolved_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].notes.[N].resolved_by.avatar_url
    string    User profile picture URL
  [N].notes.[N].resolved_by.avatar_path
    string    User profile picture path
  [N].notes.[N].resolved_by.email
    string    User email
  [N].notes.[N].resolved_by.name_cn
    string    Username (CN)
  [N].notes.[N].resolved_by.web_url
    string    User homepage
  [N].notes.[N].resolved_by.nick_name
    string    User alias
  [N].notes.[N].resolved_by.tenant_name
    string    Tenant name
  [N].notes.[N].resolved_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].notes.[N].archived
    boolean    **Definition**:
    Archived or not
  [N].notes.[N].noteable_iid
    integer    **Definition**:
    MR IID or issue IID
  [N].notes.[N].review_categories
    string    **Definition**:
    Comment type key
  [N].notes.[N].review_categories_cn
    string    **Definition**:
    Comment type name (CN)
  [N].notes.[N].review_categories_en
    string    **Definition**:
    MR version information
  [N].notes.[N].review_modules
    string    **Definition**:
    MR version information
  [N].notes.[N].severity
    string    **Definition**:
    Severity key
  [N].notes.[N].severity_cn
    string    **Definition**:
    Severity (CN)
    **Constraints**:
    - Suggestion
    - Minor
    - Major
    - Critical
  [N].notes.[N].severity_en
    string    **Definition**:
    Severity
  [N].notes.[N].file_path
    string    **Definition**:
    File path (deprecated)
  [N].notes.[N].line
    string    **Definition**:
    Line number (deprecated)
  [N].notes.[N].assignee.id
    integer    **Definition**
    User ID.
  [N].notes.[N].assignee.name
    string    **Definition**
    Username.
  [N].notes.[N].assignee.username
    string    **Definition**
    Username.
  [N].notes.[N].assignee.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].notes.[N].assignee.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].notes.[N].assignee.avatar_url
    string    User profile picture URL
  [N].notes.[N].assignee.avatar_path
    string    User profile picture path
  [N].notes.[N].assignee.email
    string    User email
  [N].notes.[N].assignee.name_cn
    string    Username (CN)
  [N].notes.[N].assignee.web_url
    string    User homepage
  [N].notes.[N].assignee.nick_name
    string    User alias
  [N].notes.[N].assignee.tenant_name
    string    Tenant name
  [N].notes.[N].assignee.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].notes.[N].proposer.id
    integer    **Definition**
    User ID.
  [N].notes.[N].proposer.name
    string    **Definition**
    Username.
  [N].notes.[N].proposer.username
    string    **Definition**
    Username.
  [N].notes.[N].proposer.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].notes.[N].proposer.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].notes.[N].proposer.avatar_url
    string    User profile picture URL
  [N].notes.[N].proposer.avatar_path
    string    User profile picture path
  [N].notes.[N].proposer.email
    string    User email
  [N].notes.[N].proposer.name_cn
    string    Username (CN)
  [N].notes.[N].proposer.web_url
    string    User homepage
  [N].notes.[N].proposer.nick_name
    string    User alias
  [N].notes.[N].proposer.tenant_name
    string    Tenant name
  [N].notes.[N].proposer.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].notes.[N].is_reply
    boolean    **Definition**:
    Reply or not
  [N].notes.[N].from_robot
    boolean    **Definition**
    Provided by the AI tool or not.
  [N].notes.[N].moderation_result
    boolean    **Definition**:
    Content approving result
  [N].notes.[N].moderation_time
    integer    **Definition**:
    Content approving time
  [N].notes.[N].moderation_status
    integer    **Definition**:
    Content approving status
  [N].repository_id
    integer    **Definition**:
    Repository ID
  [N].noteable_type
    string    **Definition**:
    Comment type
  [N].commit_id
    string    **Definition**:
    Commit record ID
  [N].repository_full_path
    string    **Definition**:
    Repository path
  [N].a_mode
    string    **Definition**:
    Old permission for the file (default value: 100644)
  [N].b_mode
    string    **Definition**:
    New permission for the file (default value: 100644)
  [N].deleted_file
    boolean    **Definition**:
    Deleted file or not
  [N].new_file
    boolean    **Definition**:
    New file or not
  [N].diff_file
    boolean    **Definition**:
    Modified file or not
  [N].added_lines
    integer    **Definition**:
    Number of new lines in the file that contains review comments.
  [N].removed_lines
    integer    **Definition**:
    Number of deleted lines in the file that contains review comments
  [N].resolved
    boolean    **Definition**:
    Resolved or not
  [N].archived
    boolean    **Definition**:
    Archived or not
  [N].review_categories
    string    **Definition**:
    Comment type key
  [N].review_categories_cn
    string    **Definition**:
    Comment type (CN)
  [N].review_categories_en
    string    **Definition**:
    Comment type
  [N].review_modules
    string    **Definition**:
    Comment module
  [N].severity
    string    **Definition**:
    Severity key
  [N].severity_cn
    string    **Definition**:
    Severity (CN)
    **Constraints**:
    - Suggestion
    - Minor
    - Major
    - Critical
  [N].severity_en
    string    **Definition**:
    Severity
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
```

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
