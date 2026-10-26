# ImportMergeRequest

This API is used to import a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/import-merge-requests`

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
  --diff_refs.[N].base_sha
    required    string    body    Common reference point of the source branch and target branch in an MR
  --diff_refs.[N].head_sha
    required    string    body    Commit point to which the source branch directs in an MR
  --diff_refs.[N].start_sha
    required    string    body    In an MR, the first commit point in the direction starting from the common reference point to the source branch.
  --iid
    required    integer    body    MR IID
  --source_branch
    required    string    body    Source branch
  --source_uniq_key
    required    string    body    Import the unique identifier
  --state
    required    string    body    Status
  --target_branch
    required    string    body    Target branch
  --target_repository_id
    required    string    body    Target repository
  --approvers.[N].accept
    optional    boolean    body    Accepted or not
  --approvers.[N].approver_id
    optional    integer    body    Approver ID
  --approvers.[N].code_owner
    optional    boolean    body    Code owner
  --author_id
    optional    integer    body    Author ID
  --branch_is_deleted
    optional    boolean    body    Whether the source branch is deleted
  --closed_at
    optional    string    body    Close time
  --created_at
    optional    string    body    Creation time
  --description
    optional    string    body    Description.
  --fork
    optional    boolean    body    Whether the source MR is a fork MR
  --import_source_from
    optional    string    body    Import source
  --labels
    optional    object    body    Label
  --merged_at
    optional    string    body    Merge time
  --remove_source_branch
    optional    boolean    body    Delete the source branch after MR merge
  --squash
    optional    boolean    body    Squash merge
  --title
    optional    string    body    Title
  --updated_at
    optional    string    body    Update time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ImportMergeRequest/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ImportMergeRequest/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approvers": [
      {
        "accept": true,
        "approver_id": 1,
        "code_owner": true
      }
    ],
    "author_id": 1,
    "branch_is_deleted": true,
    "closed_at": "value",
    "created_at": "value",
    "description": "value",
    "diff_refs": [
      {
        "base_sha": "value",
        "head_sha": "value",
        "start_sha": "value"
      }
    ],
    "fork": true,
    "iid": 1,
    "import_source_from": "value",
    "labels": "value",
    "merged_at": "value",
    "remove_source_branch": true,
    "source_branch": "value",
    "source_uniq_key": "value",
    "squash": true,
    "state": "value",
    "target_branch": "value",
    "target_repository_id": "value",
    "title": "value",
    "updated_at": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ImportMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approval_merge_request_approvers": [],
  "approval_merge_request_reviewers": [],
  "author": {
    "avatar_url": "",
    "id": 9124,
    "name": "example_name",
    "nick_name": "dev",
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "auto_merge": false,
  "closed_at": null,
  "closed_by": null,
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-11-30T17:47:53+08:00",
  "description": "merge \"ddd\" into \"master\"\nCreate file d",
  "devcloud_source_branch": "ddd",
  "diverged_commits_count": 6,
  "force_remove_source_branch": false,
  "id": 47858,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "json_merge_error": null,
  "labels": [],
  "merge_commit_sha": null,
  "merge_error": null,
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "commits_count": 1,
    "created_at": "2024-11-30T17:47:53+08:00",
    "external_diff": "diff-70760",
    "external_diff_store": 1,
    "head_commit_sha": "4f14849504009dd415b288f7ab21420933ecb516",
    "id": 70760,
    "merge_request_id": 47858,
    "real_size": "1",
    "removed_lines": 0,
    "start_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-11-30T17:47:53+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "merged_at": null,
  "merged_by": null,
  "milestone": null,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "rebase_in_progress": false,
  "repository_id": 2111983939,
  "review_mode": "approval",
  "sha": "4f14849504009dd415b288f7ab21420933ecb516",
  "source_branch": "ddd",
  "source_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "source_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "source_repository_id": 2111983939,
  "squash": false,
  "squash_commit_message": null,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "target_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "target_repository_id": 2111983939,
  "title": "Create file d",
  "updated_at": "2025-03-06T17:43:39+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/1/mergedetail?source=ddd\u0026target=master",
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
