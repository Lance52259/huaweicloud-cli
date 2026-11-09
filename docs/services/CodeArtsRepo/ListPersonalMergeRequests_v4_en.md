# ListPersonalMergeRequests

This API is used to obtain the MR list on your homepage.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/merge-requests`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --author_id
    optional    string    query    **Definition**:
    Merge request creator
  --created_after
    optional    string    query    **Definition**:
    Created after the specified time
  --created_before
    optional    string    query    **Definition**:
    Created before the specified time
  --labels
    optional    string    query    **Definition**:
    Label associated with the merge request.
  --limit
    optional    integer    query    **Definition**:
    Maximum number of records on a page.
  --merged_after
    optional    string    query    **Definition**:
    Merged after the specified time
  --merged_before
    optional    string    query    **Definition**:
    Merged before the specified time
  --merged_by
    optional    string    query    **Definition**:
    MR merger
  --offset
    optional    integer    query    **Definition**:
    Pagination parameter offset
  --only_count
    optional    boolean    query    **Definition**:
    Whether to return only the total number of merge requests
  --order_by
    optional    string    query    **Definition**:
    Sorting method
    **Constraints**:
    - created_at: sorted by creation time.
    - updated_at: sorted by update time.
    - merged_at: sorted by merge time.
  --scope
    optional    string    query    **Definition**:
    - created_by_me: merge requests created by me
    - assigned_to_me: merge requests to be merged by me
    - need_my_review: merge requests to be reviewed by me
    - need_my_approve: merge requests to be approved by me
    - all: all merge requests that I have permission to access
  --search
    optional    string    query    **Definition**:
    Filter keywords based on the merge request header and description
  --sort
    optional    string    query    **Definition**:
    Sorting order
    **Constraints**:
    - asc: ascending order
    - desc: descending order
  --source_branch
    optional    string    query    **Definition**:
    Original merge request branch
  --state
    optional    string    query    **Definition**:
    Merge request status
    **Constraints**:
    - all: returns merge requests of all statuses.
    - opened: returns merge requests that are being opened.
    - closed: returns closed merge requests
    - locked: returns locked merge requests
    - merged: returns merged merge requests
  --target_branch
    optional    string    query    **Definition**:
    MR target branch
  --updated_after
    optional    string    query    **Definition**:
    Update after the specified time
  --updated_before
    optional    string    query    **Definition**:
    Update before the specified time
  --view
    optional    string    query    **Definition**:
    Result set attribute. Different results are returned based on the given parameters.
    simple: simple data; basic: basic data
  --wip
    optional    string    query    **Definition**:
    Whether the merge request title contains the keyword WIP
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "author_id": "value",
    "created_after": "value",
    "created_before": "value",
    "labels": "value",
    "limit": 1,
    "merged_after": "value",
    "merged_before": "value",
    "merged_by": "value",
    "offset": 1,
    "only_count": true,
    "order_by": "value",
    "scope": "value",
    "search": "value",
    "sort": "value",
    "source_branch": "value",
    "state": "value",
    "target_branch": "value",
    "updated_after": "value",
    "updated_before": "value",
    "view": "value",
    "wip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListPersonalMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    MR ID.
  [N].iid
    integer    **Definition**
    No. of the MR located in the current repository.
  [N].title
    string    **Definition**
    MR title.
  [N].source_branch
    string    **Definition**
    MR source branch.
  [N].target_branch
    string    **Definition**
    MR target branch.
  [N].state
    string    **Definition**
    MR status.
  [N].created_at
    string    **Definition**
    Time when an MR was created.
  [N].updated_at
    string    **Definition**
    MR update time.
  [N].source_repository_id
    integer    **Definition**
    MR source repository ID.
  [N].review_mode
    string    **Definition**
    MR review mode.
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
  [N].closed_at
    string    **Definition**
    Time when an MR was closed.
  [N].closed_by.id
    integer    **Definition**
    User ID.
  [N].closed_by.name
    string    **Definition**
    Username.
  [N].closed_by.username
    string    **Definition**
    Username.
  [N].closed_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].closed_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].closed_by.avatar_url
    string    User profile picture URL
  [N].closed_by.avatar_path
    string    User profile picture path
  [N].closed_by.email
    string    User email
  [N].closed_by.name_cn
    string    Username (CN)
  [N].closed_by.web_url
    string    User homepage
  [N].closed_by.nick_name
    string    User alias
  [N].closed_by.tenant_name
    string    Tenant name
  [N].closed_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].merged_at
    string    **Definition**
    Time when an MR was merged.
  [N].merged_by.id
    integer    **Definition**
    User ID.
  [N].merged_by.name
    string    **Definition**
    Username.
  [N].merged_by.username
    string    **Definition**
    Username.
  [N].merged_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].merged_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].merged_by.avatar_url
    string    User profile picture URL
  [N].merged_by.avatar_path
    string    User profile picture path
  [N].merged_by.email
    string    User email
  [N].merged_by.name_cn
    string    Username (CN)
  [N].merged_by.web_url
    string    User homepage
  [N].merged_by.nick_name
    string    User alias
  [N].merged_by.tenant_name
    string    Tenant name
  [N].merged_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].pipeline_status
    string    **Definition**
    MR pipeline status.
  [N].codequality_status
    string    **Definition**
    MR code quality status.
  [N].pipeline_status_with_code_quality
    string    **Definition**
    MR pipeline status.
  [N].notes
    integer    **Definition**
    MR review comment.
  [N].source_repository.id
    integer    Repository ID.
  [N].source_repository.description
    string    Repository description
  [N].source_repository.name
    string    Repository name
  [N].source_repository.name_with_namespace
    string    Organization name/Organization name.../Repository name
  [N].source_repository.path
    string    Repository path
  [N].source_repository.path_with_namespace
    string    Complete repository path
  [N].source_repository.created_at
    string    Creation time
  [N].source_repository.updated_at
    string    Update time.
  [N].source_repository.archived
    boolean    Archived or not
  [N].source_repository.is_kia
    boolean    Confidential or not
  [N].source_repository.ssh_url_to_repo
    string    Repository SSH address
  [N].source_repository.http_url_to_repo
    string    Repository HTTP address
  [N].source_repository.web_url
    string    Repository page link
  [N].source_repository.readme_url
    string    Link to the readme file of the repository
  [N].source_repository.project_id
    string    Project ID
  [N].source_repository.project_name
    string    Project name
  [N].source_repository.develop_mode
    string    Repository development modes: normal and CR
  [N].source_repository.moderation_result
    boolean    Approving status
  [N].target_repository.id
    integer    Repository ID.
  [N].target_repository.description
    string    Repository description
  [N].target_repository.name
    string    Repository name
  [N].target_repository.name_with_namespace
    string    Organization name/Organization name.../Repository name
  [N].target_repository.path
    string    Repository path
  [N].target_repository.path_with_namespace
    string    Complete repository path
  [N].target_repository.created_at
    string    Creation time
  [N].target_repository.updated_at
    string    Update time.
  [N].target_repository.archived
    boolean    Archived or not
  [N].target_repository.is_kia
    boolean    Confidential or not
  [N].target_repository.ssh_url_to_repo
    string    Repository SSH address
  [N].target_repository.http_url_to_repo
    string    Repository HTTP address
  [N].target_repository.web_url
    string    Repository page link
  [N].target_repository.readme_url
    string    Link to the readme file of the repository
  [N].target_repository.project_id
    string    Project ID
  [N].target_repository.project_name
    string    Project name
  [N].target_repository.develop_mode
    string    Repository development modes: normal and CR
  [N].target_repository.moderation_result
    boolean    Approving status
  [N].web_url
    string    **Definition**
    MR URL.
  [N].added_lines
    integer    **Definition**
    Lines of code added in an MR.
  [N].removed_lines
    integer    **Definition**
    Lines of code deleted in an MR.
  [N].merge_request_type
    string    **Definition**
    MR review mode.
  [N].source_git_url
    string    **Definition**
    MR Git address.
  [N].labels.[N].{*}
    object    -
  [N].score
    integer    **Definition**
    MR score.
  [N].min_merged_score
    integer    **Definition**
    Minimum merge score of an MR.
  [N].source_product_id
    string    **Definition**
    MR source project ID.
  [N].target_product_id
    string    **Definition**
    MR target project ID.
  [N].product_name
    string    **Definition**
    MR project name.
  [N].notes_count.notes_count
    integer    Total number of review comments
  [N].notes_count.unresolved_notes_count
    integer    Number of unresolved review comments
  [N].notes_count.already_resolved_count
    integer    Number of resolved review comments
  [N].notes_count.need_resolved_count
    integer    Total number of review comments to be resolved
  [N].moderation_result
    boolean    **Definition**
    MR approving result.
  [N].moderation_time
    integer    **Definition**
    MR approving time.
  [N].moderation_status
    integer    **Definition**
    MR approving status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": 0,
  "author": {
    "error_message": null,
    "id": 9124,
    "name": "test",
    "name_cn": "test",
    "nick_name": "beta_dv",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "closed_at": "2025-05-21T12:03:32+08:00",
  "closed_by": null,
  "codequality_status": null,
  "created_at": "2025-05-21T12:03:32+08:00",
  "id": 72674,
  "iid": 7,
  "labels": [
    {
      "color": "#000",
      "description": "456",
      "id": 8,
      "name": "Bug",
      "textColor": "#FFFFFF",
      "title": "Bug",
      "type": null
    },
    {
      "color": "#000",
      "description": "456",
      "id": 7,
      "name": "bug",
      "textColor": "#FFFFFF",
      "title": "bug",
      "type": null
    }
  ],
  "merge_request_type": "MergeRequest",
  "merged_at": null,
  "merged_by": null,
  "min_merged_score": null,
  "moderation_result": null,
  "moderation_status": null,
  "moderation_time": null,
  "notes": 0,
  "notes_count": null,
  "pipeline_status": "",
  "pipeline_status_with_code_quality": "",
  "product_name": null,
  "removed_lines": 0,
  "review_mode": "approval",
  "score": 0,
  "source_branch": "ddd1",
  "source_git_url": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
  "source_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "source_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": null,
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "moderation_result": null,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": null,
    "project_name": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00"
  },
  "source_repository_id": 2111983939,
  "state": "opened",
  "target_branch": "master",
  "target_project_id": null,
  "target_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": null,
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "moderation_result": null,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": null,
    "project_name": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00"
  },
  "title": "Create a file",
  "updated_at": "2025-06-17T15:30:02+08:00",
  "web_url": "https://example.com/********/2111983939/7/mergedetail?source=ddd1\u0026target=master"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000002",
  "error_msg": "Recognize authentication information failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
