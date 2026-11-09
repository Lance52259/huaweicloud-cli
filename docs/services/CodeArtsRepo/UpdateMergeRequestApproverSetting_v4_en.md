# UpdateMergeRequestApproverSetting

This API is used to update MR approving settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/approver-settings/{{setting_id}}`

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
  --setting_id
    required    integer    path    **Definition**
    Merge request (MR) approving setting ID.
  --append_approver_ids.[N]
    optional    array<integer>    body    ID list of approvers to be added
  --append_approvers.[N]
    optional    array<object>    body    User information
  --append_reviewer_ids.[N]
    optional    array<integer>    body    ID list of reviewers to be added
  --append_reviewers.[N]
    optional    array<object>    body    User information
  --approval_required_approvers
    optional    integer    body    Minimum number of approvers
  --approval_required_reviewers
    optional    integer    body    Minimum number of reviewers
  --approver_ids.[N]
    optional    array<integer>    body    Approver ID list
  --approvers.[N]
    optional    array<object>    body    User information
  --approvers_from_project
    optional    boolean    body    Whether to add approvers or reviewers only from the following
  --assignee_ids.[N]
    optional    array<integer>    body    Merger ID list
  --assignees.[N]
    optional    array<object>    body    User information
  --id
    optional    string    body    **Definition**
    Primary key ID.
  --is_use_approval
    optional    boolean    body    Approval mode or not. Approval mode: true; score mode: false
  --only_merge_when_pipeline_pass
    optional    boolean    body    Whether to enable the pipeline gate
  --reset_approvals_on_push
    optional    boolean    body    Whether to reset approving gate status during push
  --reset_reviewers_on_push
    optional    boolean    body    Whether to reset review gate status during push
  --reviewer_ids.[N]
    optional    array<integer>    body    Reviewer ID list
  --reviewers.[N]
    optional    array<object>    body    User information
  --target
    optional    string    body    **Definition**
    Branch. The asterisk (*) can be used as a wildcard. For example, dev* indicates all branches starting with dev.
  --target_type
    optional    string    body    Setting type. Currently, only the branch type is available.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "append_approver_ids": [
      {}
    ],
    "append_approvers": [
      {}
    ],
    "append_reviewer_ids": [
      {}
    ],
    "append_reviewers": [
      {}
    ],
    "approval_required_approvers": 0,
    "approval_required_reviewers": 0,
    "approver_ids": [
      {}
    ],
    "approvers": [
      {}
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "assignees": [
      {}
    ],
    "id": "string",
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "reviewers": [
      {}
    ],
    "target": "string",
    "target_type": "branch"
  },
  "path": {
    "repository_id": 1,
    "setting_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Primary key ID.
  target
    string    **Definition**
    Branch. The asterisk (*) can be used as a wildcard. For example, dev* indicates all branches starting with dev.
  target_type
    string    Setting type. Currently, only the branch type is available.
  is_use_approval
    boolean    Approval mode or not. Approval mode: true; score mode: false
  approval_required_reviewers
    integer    Minimum number of reviewers
  approval_required_approvers
    integer    Minimum number of approvers
  reset_approvals_on_push
    boolean    Whether to reset approving gate status during push
  reset_reviewers_on_push
    boolean    Whether to reset review gate status during push
  approvers_from_project
    boolean    Whether to add approvers or reviewers only from the following
  append_reviewer_ids.[N]
    array<integer>    ID list of reviewers to be added
  append_reviewers.[N]
    array<object>    User information
  append_approver_ids.[N]
    array<integer>    ID list of approvers to be added
  append_approvers.[N]
    array<object>    User information
  only_merge_when_pipeline_pass
    boolean    Whether to enable the pipeline gate
  assignee_ids.[N]
    array<integer>    Merger ID list
  assignees.[N]
    array<object>    User information
  approver_ids.[N]
    array<integer>    Approver ID list
  approvers.[N]
    array<object>    User information
  reviewer_ids.[N]
    array<integer>    Reviewer ID list
  reviewers.[N]
    array<object>    User information
```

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
