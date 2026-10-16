# UpdateProjectMergeRequestApproverSetting

This API is used to update project MR approving settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/approver-settings/{{setting_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --setting_id
    required    integer    path    **Definition**
    Merge request (MR) approving setting ID.
  --append_approver_ids.[N]
    optional    array<integer>    body    Add approver user ID list
  --append_reviewer_ids.[N]
    optional    array<integer>    body    Add reviewer user ID list
  --approval_required_approvers
    optional    integer    body    Minimum number of approvers
  --approval_required_reviewers
    optional    integer    body    Minimum number of reviewers
  --approver_ids.[N]
    optional    array<integer>    body    Approver user ID list
  --approvers_from_project
    optional    boolean    body    Whether to add approvers or reviewers only from the following
  --assignee_ids.[N]
    optional    array<integer>    body    Merger user ID list
  --is_use_approval
    optional    boolean    body    False: "Minimum number of reviewers", "Minimum number of approvers", "Reset approvers when code is re-pushed", "Reset reviewers when code is re-pushed", and "add approvers or reviewers only from the following" are set to default values
  --only_merge_when_pipeline_pass
    optional    boolean    body    Whether to enable the pipeline gate
  --reset_approvals_on_push
    optional    boolean    body    Whether to reset approving gate status during push
  --reset_reviewers_on_push
    optional    boolean    body    Whether to reset review gate status during push
  --reviewer_ids.[N]
    optional    array<integer>    body    Reviewer user ID list
  --target
    optional    string    body    Configure a branch. The asterisk (*) can be used as a wildcard. For example, dev* indicates all branches starting with dev.
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "append_approver_ids": [
      {}
    ],
    "append_reviewer_ids": [
      {}
    ],
    "approval_required_approvers": 1,
    "approval_required_reviewers": 1,
    "approver_ids": [
      {}
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "target": "value"
  },
  "path": {
    "project_id": "value",
    "setting_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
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
