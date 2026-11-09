# CreateMergeRequest

This API is used to create a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/merge-requests`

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
  --source_branch
    required    string    body    Source branch
  --target_branch
    required    string    body    Target branch
  --title
    required    string    body    MR title
  --approval_approvers_ids
    optional    string    body    Approver IDs, which are separated by commas (,)
  --approval_reviewer_ids
    optional    string    body    Reviewer IDs in the approval mode, which are separated by commas (,)
  --assignee_ids
    optional    string    body    Merger IDs, which are separated by commas (,)
  --description
    optional    string    body    MR description
  --force_remove_source_branch
    optional    boolean    body    Automatically delete source branch after merge
  --is_use_temp_branch
    optional    boolean    body    Create an MR using a temporary branch
  --labels
    optional    object    body    Label names, which are separated by commas (,)
  --milestone_id
    optional    integer    body    Milestone ID
  --only_assignee_can_merge
    optional    boolean    body    Only mergers can merge
  --reviewer_ids
    optional    string    body    Scorer IDs in the score mode, which are separated by commas (,)
  --squash
    optional    boolean    body    Squash merge
  --squash_commit_message
    optional    string    body    Squash merge information
  --target_repository_id
    optional    integer    body    Target repository ID
  --work_item_ids.[N]
    optional    array<string>    body    E2E ticket number
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approval_approvers_ids": "string",
    "approval_reviewer_ids": "string",
    "assignee_ids": "string",
    "description": "string",
    "force_remove_source_branch": true,
    "is_use_temp_branch": true,
    "labels": {},
    "milestone_id": 0,
    "only_assignee_can_merge": true,
    "reviewer_ids": "string",
    "source_branch": "string",
    "squash": true,
    "squash_commit_message": "string",
    "target_branch": "string",
    "target_repository_id": 0,
    "title": "string",
    "work_item_ids": [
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
hcloud CodeArtsRepo CreateMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    MR ID
  iid
    integer    MR IID
  repository_id
    integer    Target repository ID
  title
    string    MR title
  description
    string    MR description
  state
    string    MR status
  created_at
    string    Creation time
  updated_at
    string    Update time.
  source_branch
    string    Source branch
  target_branch
    string    Target branch
  is_source_branch_protected
    boolean    Whether the source branch is a protected branch
  is_source_branch_default
    boolean    Whether the source branch is the default branch.
  devcloud_source_branch
    string    Source branch
  upvotes
    integer    Number of merge request likes.
  downvotes
    integer    Number of merge request dislikes.
  author.id
    integer    User ID
  author.name
    string    Name
  author.username
    string    Username
  author.state
    string    Status
  author.avatar_url
    string    Profile picture URL
  author.web_url
    string    Homepage URL
  author.nick_name
    string    User alias
  author.tenant_name
    string    Tenant name
  author.has_permission
    boolean    **Definition**
    Whether the user has the related permission.
    **Range**
    **true**: The user has the permission.
    **false**: The user does not have the permission.
  assignee.id
    integer    User ID
  assignee.name
    string    Name
  assignee.username
    string    Username
  assignee.state
    string    Status
  assignee.avatar_url
    string    Profile picture URL
  assignee.web_url
    string    Homepage URL
  assignee.nick_name
    string    User alias
  assignee.tenant_name
    string    Tenant name
  assignee.has_permission
    boolean    **Definition**
    Whether the user has the related permission.
    **Range**
    **true**: The user has the permission.
    **false**: The user does not have the permission.
  source_repository_id
    integer    Source repository ID
  target_repository_id
    integer    Target repository ID
  source_project_id
    string    Source project ID
  target_project_id
    string    Target project ID
  labels.[N]
    array<object>    Label
  work_in_progress
    boolean    Work in progress (WIP)
  milestone.id
    integer    Milestone ID
  milestone.iid
    integer    Milestone IID
  milestone.repository_id
    integer    Repository ID.
  milestone.title
    string    Milestone title
  milestone.description
    string    Milestone description
  milestone.state
    string    Status
  milestone.created_at
    string    Creation time
  milestone.updated_at
    string    Update time.
  milestone.due_date
    string    Expiration time
  milestone.start_date
    string    Start time
  milestone.repository_path
    string    Repository path
  milestone.web_url
    string    Homepage URL
  merge_when_build_succeeds
    boolean    Automatically merged when the pipeline is successful
  merge_status
    string    Mergeable status
  sha
    string    Latest commit of the current MR
  merge_commit_sha
    string    Merge commit node
  subscribed
    boolean    Subscription
  merged_by.id
    integer    User ID
  merged_by.name
    string    Name
  merged_by.username
    string    Username
  merged_by.state
    string    Status
  merged_by.avatar_url
    string    Profile picture URL
  merged_by.web_url
    string    Homepage URL
  merged_by.nick_name
    string    User alias
  merged_by.tenant_name
    string    Tenant name
  merged_by.has_permission
    boolean    **Definition**
    Whether the user has the related permission.
    **Range**
    **true**: The user has the permission.
    **false**: The user does not have the permission.
  merged_at
    string    Merge time
  closed_by.id
    integer    User ID
  closed_by.name
    string    Name
  closed_by.username
    string    Username
  closed_by.state
    string    Status
  closed_by.avatar_url
    string    Profile picture URL
  closed_by.web_url
    string    Homepage URL
  closed_by.nick_name
    string    User alias
  closed_by.tenant_name
    string    Tenant name
  closed_by.has_permission
    boolean    **Definition**
    Whether the user has the related permission.
    **Range**
    **true**: The user has the permission.
    **false**: The user does not have the permission.
  closed_at
    string    Close time
  user_notes_count
    integer    Number of review comments
  should_remove_source_branch
    boolean    Whether to delete the source branch.
  force_remove_source_branch
    boolean    Delete source branch after merge
  web_url
    string    Homepage URL
  merge_request_diff.id
    integer    Diff ID of an MR
  merge_request_diff.state
    string    Status
  merge_request_diff.merge_request_id
    integer    MR ID
  merge_request_diff.created_at
    string    Creation time
  merge_request_diff.updated_at
    string    Update time.
  merge_request_diff.base_commit_sha
    string    Base commit node
  merge_request_diff.real_size
    string    Number of diff files
  merge_request_diff.head_commit_sha
    string    Head commit node
  merge_request_diff.start_commit_sha
    string    Start commit node
  merge_request_diff.commits_count
    integer    Number of commits
  merge_request_diff.external_diff
    string    External diff file
  merge_request_diff.external_diff_store
    integer    External difference storage
  merge_request_diff.stored_externally
    boolean    External storage or not
  merge_request_diff.added_lines
    integer    Number of new lines
  merge_request_diff.removed_lines
    integer    Number of deleted lines
  merge_request_reviewers_count
    integer    Number of scorers
  merge_request_review_count
    integer    Scoring
  merge_request_reviewer_list.[N].id
    integer    Scorer ID
  merge_request_reviewer_list.[N].username
    string    Scorer name
  merge_request_reviewer_list.[N].name
    string    Scorer name
  merge_request_reviewer_list.[N].nick_name
    string    Scorer alias
  merge_request_reviewer_list.[N].state
    boolean    Scorer status
  merge_request_reviewer_list.[N].score
    integer    Scoring
  merge_request_reviewer_list.[N].tenant_name
    string    Tenant name
  merge_request_assignee_list.[N].id
    integer    User ID
  merge_request_assignee_list.[N].name
    string    Name
  merge_request_assignee_list.[N].username
    string    Username
  merge_request_assignee_list.[N].state
    string    Status
  merge_request_assignee_list.[N].avatar_url
    string    Profile picture URL
  merge_request_assignee_list.[N].web_url
    string    Homepage URL
  merge_request_assignee_list.[N].nick_name
    string    User alias
  merge_request_assignee_list.[N].tenant_name
    string    Tenant name
  merge_request_assignee_list.[N].has_permission
    boolean    **Definition**
    Whether the user has the related permission.
    **Range**
    **true**: The user has the permission.
    **false**: The user does not have the permission.
  notes
    integer    Review comment
  codecheck_state
    integer    Code check status
  codecheck_defect_count
    integer    Code check issues
  merge_request_related_work_items.[N].id
    integer    Association ID
  merge_request_related_work_items.[N].user_id
    string    User ID
  merge_request_related_work_items.[N].repo_id
    integer    Repository ID
  merge_request_related_work_items.[N].merge_request_id
    integer    MR ID
  merge_request_related_work_items.[N].target_branch
    string    Target branch
  merge_request_related_work_items.[N].source_branch
    string    Source branch
  merge_request_related_work_items.[N].merge_request_title
    string    MR title
  merge_request_related_work_items.[N].merge_request_url
    string    MR URL
  merge_request_related_work_items.[N].merge_request_state
    string    MR status
  merge_request_related_work_items.[N].related_id
    string    Associated ticket ID
  merge_request_related_work_items.[N].related_title
    string    Associated ticket title
  merge_request_related_work_items.[N].related_url
    string    Associated ticket URL
  merge_request_related_work_items.[N].result
    integer    Association result
  merge_request_related_work_items.[N].message
    string    Association result information
  merge_request_related_work_items.[N].create_at
    string    Creation time
  merge_request_related_work_items.[N].update_at
    string    Update time.
  merge_request_related_work_items.[N].subject
    string    Topic
  merge_request_related_work_items.[N].tracker
    object    Ticket follower
  merge_request_related_work_items.[N].status
    object    Status
  diverged_commits_count
    integer    Number of commits that a source branch is behind
  moderation_result
    boolean    Approving result
  moderation_time
    integer    Timestamp of approving submission
  moderation_status
    integer    Approving status code
  is_use_temp_branch
    boolean    Use temporary branch or not
  only_assignee_can_merge
    boolean    Only mergers can merge.
  approval_merge_request_approvers.[N].id
    integer    User ID
  approval_merge_request_approvers.[N].username
    string    Username
  approval_merge_request_approvers.[N].name
    string    Username
  approval_merge_request_approvers.[N].nick_name
    string    User alias
  approval_merge_request_approvers.[N].name_cn
    string    Name (CN)
  approval_merge_request_approvers.[N].email
    string    Email
  approval_merge_request_approvers.[N].state
    string    Status
  approval_merge_request_approvers.[N].updated_at
    string    Update time
  approval_merge_request_approvers.[N].avatar_url
    string    Profile picture URL
  approval_merge_request_approvers.[N].tenant_name
    string    Tenant name
  approval_merge_request_approvers.[N].approver_comment
    string    Approving comments
  review_mode
    string    MR mode
  squash
    boolean    Squash merge
  squash_commit_message
    string    Squash commit information
  rebase_in_progress
    boolean    Whether rebase is in progress
  source_repository.id
    integer    Repository ID.
  source_repository.description
    string    Repository description
  source_repository.name
    string    Repository name
  source_repository.name_with_namespace
    string    Organization name/Organization name.../Repository name
  source_repository.path
    string    Repository path
  source_repository.path_with_namespace
    string    Complete repository path
  source_repository.created_at
    string    Creation time
  source_repository.updated_at
    string    Update time.
  source_repository.archived
    boolean    Archived or not
  source_repository.is_kia
    boolean    Confidential or not
  source_repository.ssh_url_to_repo
    string    Repository SSH address
  source_repository.http_url_to_repo
    string    Repository HTTP address
  source_repository.web_url
    string    Repository page link
  source_repository.readme_url
    string    Link to the readme file of the repository
  source_repository.project_id
    string    Project ID
  source_repository.project_name
    string    Project name
  source_repository.develop_mode
    string    Repository development modes: normal and CR
  source_repository.moderation_result
    boolean    Approving status
  target_repository.id
    integer    Repository ID.
  target_repository.description
    string    Repository description
  target_repository.name
    string    Repository name
  target_repository.name_with_namespace
    string    Organization name/Organization name.../Repository name
  target_repository.path
    string    Repository path
  target_repository.path_with_namespace
    string    Complete repository path
  target_repository.created_at
    string    Creation time
  target_repository.updated_at
    string    Update time.
  target_repository.archived
    boolean    Archived or not
  target_repository.is_kia
    boolean    Confidential or not
  target_repository.ssh_url_to_repo
    string    Repository SSH address
  target_repository.http_url_to_repo
    string    Repository HTTP address
  target_repository.web_url
    string    Repository page link
  target_repository.readme_url
    string    Link to the readme file of the repository
  target_repository.project_id
    string    Project ID
  target_repository.project_name
    string    Project name
  target_repository.develop_mode
    string    Repository development modes: normal and CR
  target_repository.moderation_result
    boolean    Approving status
  is_source_branch_exist
    boolean    Whether the source branch exists
  merge_request_type
    string    MR type
  topic
    string    Topic associated with the merge request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approval_merge_request_approvers": [],
  "author": {
    "avatar_url": null,
    "id": 1130646,
    "name": "example_name",
    "nick_name": "example_name",
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-08-14T14:17:39+08:00",
  "description": "merge \\asfd\\ into \\master\\\\n Update README.md",
  "devcloud_source_branch": "asfd",
  "diverged_commits_count": 0,
  "force_remove_source_branch": false,
  "id": 1242586,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "labels": [],
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "commits_count": 1,
    "created_at": "2024-08-14T14:17:39+08:00",
    "external_diff": "diff-1286204",
    "external_diff_store": 1,
    "head_commit_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
    "id": 1286204,
    "merge_request_id": 1242586,
    "real_size": 1,
    "removed_lines": 1,
    "start_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-08-14T14:17:39+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "review_mode": "approval",
  "sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
  "source_branch": "asfd",
  "source_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "source_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "source_repository_id": 2663641,
  "squash": false,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "target_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "target_repository_id": 2663641,
  "title": "Update README.md",
  "updated_at": "2025-01-06T15:38:31+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2663641/1/mergedetail?source\\u003dasfd\\u0026target\\u003dmaster",
  "work_in_progress": false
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
