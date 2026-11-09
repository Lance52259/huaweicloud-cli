# ShowMergeRequestSetting

This API is used to obtain the merge request settings of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/setting`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowMergeRequestSetting/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Primary key ID.
  disable_merge_by_self
    boolean    **Definition**
    Cannot merge one's own merge requests.
  disable_approve_by_self
    boolean    **Definition**
    Cannot approve one's own merge requests.
  disable_review_by_self
    boolean    **Definition**
    Cannot review one's own merge requests.
  created_at
    string    **Definition**
    Creation time.
  updated_at
    string    **Definition**
    Update time.
  can_force_merge
    boolean    **Definition**
    Allow repo administrator or project manager to forcibly merge code.
  disable_squash_merge
    boolean    **Definition**
    Forbid squash merge (Forbid to select squash merge when creating an MR).
  must_relate_issue
    boolean    **Definition**
    Must be associated with CodeArts Req.
  need_relate_issue_branches
    string    **Definition**
    Must be associated with CodeArts Req - Select the target branch and configure the MR policy (a character string in which branches are separated by commas).
  need_all_issues_check_passed
    boolean    **Definition**
    Must be associated with CodeArts Req - All E2E ticket numbers must pass the verification.
  review_mode
    string    **Definition**
    Merge method.
  add_notes_after_merged
    boolean    **Definition**
    Allow code review and comment for merged or closed MRs.
  merged_commit_author
    string    **Definition**
    merged_by: Use MR merger to generate Merge Commit.
    created_by: Use MR creator to generate Merge Commit.
  evaluation_role
    integer    **Definition**
    Whether to use the score as a merge gate - roles that participate in the evaluation.
    29: Developer
    30: Developer and committer
    35: Committer
    40: None
  evaluation_merge_gate
    boolean    **Definition**
    Use score as a merge gate.
  mark_auto_merged_mr_as_closed
    boolean    **Definition**
    Whether to mark the automatically merged MRs as closed.
  delete_source_branch_when_merged
    boolean    **Definition**
    Delete source branch after merge for new MRs.
  auto_squash_merge
    boolean    **Definition**
    Enable Squash merge for new MRs.
  squash_merge_with_no_merge_commit
    boolean    **Definition**
    Do not generate Merge nodes during Squash merge.
  only_allow_one_issue_check_passed
    boolean    **Definition**
    Associate only one ticket number.
  enable_custom_evaluation
    boolean    **Definition**
    Enable MR custom evaluation dimension type (MR evaluation settings).
  evaluation_types.[N].id
    integer    **Definition**
    Custom evaluation primary key ID.
  evaluation_types.[N].name
    string    **Definition**
    Custom evaluation name.
  can_reopen
    boolean    **Definition**
    Cannot re-open a closed MR.
  only_allow_merge_if_all_discussions_are_resolved
    boolean    **Definition**
    Merge after all reviews are resolved.
  merge_method
    string    **Definition**
    Merge method.
    merge: Merge commit.
    rebase_merge: Merge commit with semi-linear history.
    ff: Fast-forward.
  only_allow_merge_if_vote_bigger_than
    integer    **Definition**
    Minimum score for merge in the score mode.
  only_assignee_can_merge
    boolean    **Definition**
    Only these mergers can merge MRs.
  repository_id
    integer    **Definition**
    Repository ID.
  has_evaluation_permission
    boolean    **Definition**
    Whether the caller has the score permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "add_notes_after_merged": false,
  "auto_squash_merge": true,
  "can_force_merge": false,
  "can_reopen": true,
  "created_at": "2025-02-25T19:44:44+08:00",
  "delete_source_branch_when_merged": false,
  "disable_approve_by_self": false,
  "disable_merge_by_self": false,
  "disable_review_by_self": false,
  "disable_squash_merge": false,
  "enable_custom_evaluation": true,
  "evaluation_merge_gate": true,
  "evaluation_role": 35,
  "evaluation_types": [
    {
      "id": 32,
      "name": "a"
    },
    {
      "id": 33,
      "name": "b"
    }
  ],
  "has_evaluation_permission": null,
  "id": 3223015,
  "mark_auto_merged_mr_as_closed": false,
  "merge_method": "ff",
  "merged_commit_author": "created_by",
  "must_relate_issue": false,
  "need_all_issues_check_passed": false,
  "need_relate_issue_branches": null,
  "only_allow_merge_if_all_discussions_are_resolved": false,
  "only_allow_merge_if_vote_bigger_than": 0,
  "only_allow_one_issue_check_passed": false,
  "only_assignee_can_merge": true,
  "repository_id": 2111987241,
  "review_mode": "vote",
  "squash_merge_with_no_merge_commit": false,
  "updated_at": "2025-02-25T20:07:32+08:00"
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
