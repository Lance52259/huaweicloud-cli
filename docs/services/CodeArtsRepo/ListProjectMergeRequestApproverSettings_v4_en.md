# ListProjectMergeRequestApproverSettings

This API is used to obtain project MR approving settings list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/approver-settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListProjectMergeRequestApproverSettings/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
