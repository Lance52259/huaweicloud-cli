# ListGroupMergeRequestApproverSettings

This API is used to obtain repository group MR approving setting list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/approver-settings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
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

```bash
hcloud CodeArtsRepo ListGroupMergeRequestApproverSettings/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**
    Primary key ID.
  [N].target
    string    **Definition**
    Branch. The asterisk (*) can be used as a wildcard. For example, dev* indicates all branches starting with dev.
  [N].target_type
    string    Setting type. Currently, only the branch type is available.
  [N].is_use_approval
    boolean    Approval mode or not. Approval mode: true; score mode: false
  [N].approval_required_reviewers
    integer    Minimum number of reviewers
  [N].approval_required_approvers
    integer    Minimum number of approvers
  [N].reset_approvals_on_push
    boolean    Whether to reset approving gate status during push
  [N].reset_reviewers_on_push
    boolean    Whether to reset review gate status during push
  [N].approvers_from_project
    boolean    Whether to add approvers or reviewers only from the following
  [N].append_reviewer_ids.[N]
    array<integer>    ID list of reviewers to be added
  [N].append_reviewers.[N]
    array<object>    User information
  [N].append_approver_ids.[N]
    array<integer>    ID list of approvers to be added
  [N].append_approvers.[N]
    array<object>    User information
  [N].only_merge_when_pipeline_pass
    boolean    Whether to enable the pipeline gate
  [N].assignee_ids.[N]
    array<integer>    Merger ID list
  [N].assignees.[N]
    array<object>    User information
  [N].approver_ids.[N]
    array<integer>    Approver ID list
  [N].approvers.[N]
    array<object>    User information
  [N].reviewer_ids.[N]
    array<integer>    Reviewer ID list
  [N].reviewers.[N]
    array<object>    User information
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "append_approver_ids": [],
    "append_approvers": [],
    "append_reviewer_ids": [],
    "append_reviewers": [],
    "approval_required_approvers": 0,
    "approval_required_reviewers": 0,
    "approver_ids": [],
    "approvers": [],
    "approvers_from_project": false,
    "assignee_ids": [],
    "assignees": [],
    "id": 330,
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [],
    "reviewers": [],
    "target": "dev",
    "target_type": "branch"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CH.00405011",
  "error_msg": "Request error."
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
