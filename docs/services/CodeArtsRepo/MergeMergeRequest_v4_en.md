# MergeMergeRequest

This API is used to merge a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/merge`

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
  --force_merge
    optional    boolean    body    Force push
  --squash
    optional    boolean    body    Squash merge
  --squash_commit_message
    optional    string    body    Squash merge information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo MergeMergeRequest/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo MergeMergeRequest/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "force_merge": true,
    "squash": true,
    "squash_commit_message": "value"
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
hcloud CodeArtsRepo MergeMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
