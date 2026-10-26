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
    optional    object    body    Entity list of approvers to be added
  --append_approvers.[N].avatar_path
    optional    string    body    User profile picture path
  --append_approvers.[N].avatar_url
    optional    string    body    User profile picture URL
  --append_approvers.[N].email
    optional    string    body    User email
  --append_approvers.[N].error_message
    optional    string    body    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  --append_approvers.[N].id
    optional    integer    body    **Definition**
    User ID.
  --append_approvers.[N].name
    optional    string    body    **Definition**
    Username.
  --append_approvers.[N].name_cn
    optional    string    body    Username (CN)
  --append_approvers.[N].nick_name
    optional    string    body    User alias
  --append_approvers.[N].service_license_status
    optional    integer    body    Service-level permission status. 0: disabled; 1: enabled
  --append_approvers.[N].state
    optional    string    body    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  --append_approvers.[N].tenant_name
    optional    string    body    Tenant name
  --append_approvers.[N].username
    optional    string    body    **Definition**
    Username.
  --append_approvers.[N].web_url
    optional    string    body    User homepage
  --append_reviewer_ids.[N]
    optional    array<integer>    body    ID list of reviewers to be added
  --append_reviewers.[N]
    optional    object    body    Entity list of reviewers to be added
  --append_reviewers.[N].avatar_path
    optional    string    body    User profile picture path
  --append_reviewers.[N].avatar_url
    optional    string    body    User profile picture URL
  --append_reviewers.[N].email
    optional    string    body    User email
  --append_reviewers.[N].error_message
    optional    string    body    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  --append_reviewers.[N].id
    optional    integer    body    **Definition**
    User ID.
  --append_reviewers.[N].name
    optional    string    body    **Definition**
    Username.
  --append_reviewers.[N].name_cn
    optional    string    body    Username (CN)
  --append_reviewers.[N].nick_name
    optional    string    body    User alias
  --append_reviewers.[N].service_license_status
    optional    integer    body    Service-level permission status. 0: disabled; 1: enabled
  --append_reviewers.[N].state
    optional    string    body    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  --append_reviewers.[N].tenant_name
    optional    string    body    Tenant name
  --append_reviewers.[N].username
    optional    string    body    **Definition**
    Username.
  --append_reviewers.[N].web_url
    optional    string    body    User homepage
  --approval_required_approvers
    optional    integer    body    Minimum number of approvers
  --approval_required_reviewers
    optional    integer    body    Minimum number of reviewers
  --approver_ids.[N]
    optional    array<integer>    body    Approver ID list
  --approvers.[N]
    optional    object    body    Approver entity list
  --approvers.[N].avatar_path
    optional    string    body    User profile picture path
  --approvers.[N].avatar_url
    optional    string    body    User profile picture URL
  --approvers.[N].email
    optional    string    body    User email
  --approvers.[N].error_message
    optional    string    body    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  --approvers.[N].id
    optional    integer    body    **Definition**
    User ID.
  --approvers.[N].name
    optional    string    body    **Definition**
    Username.
  --approvers.[N].name_cn
    optional    string    body    Username (CN)
  --approvers.[N].nick_name
    optional    string    body    User alias
  --approvers.[N].service_license_status
    optional    integer    body    Service-level permission status. 0: disabled; 1: enabled
  --approvers.[N].state
    optional    string    body    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  --approvers.[N].tenant_name
    optional    string    body    Tenant name
  --approvers.[N].username
    optional    string    body    **Definition**
    Username.
  --approvers.[N].web_url
    optional    string    body    User homepage
  --approvers_from_project
    optional    boolean    body    Whether to add approvers or reviewers only from the following
  --assignee_ids.[N]
    optional    array<integer>    body    Merger ID list
  --assignees.[N]
    optional    object    body    Merger entity list
  --assignees.[N].avatar_path
    optional    string    body    User profile picture path
  --assignees.[N].avatar_url
    optional    string    body    User profile picture URL
  --assignees.[N].email
    optional    string    body    User email
  --assignees.[N].error_message
    optional    string    body    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  --assignees.[N].id
    optional    integer    body    **Definition**
    User ID.
  --assignees.[N].name
    optional    string    body    **Definition**
    Username.
  --assignees.[N].name_cn
    optional    string    body    Username (CN)
  --assignees.[N].nick_name
    optional    string    body    User alias
  --assignees.[N].service_license_status
    optional    integer    body    Service-level permission status. 0: disabled; 1: enabled
  --assignees.[N].state
    optional    string    body    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  --assignees.[N].tenant_name
    optional    string    body    Tenant name
  --assignees.[N].username
    optional    string    body    **Definition**
    Username.
  --assignees.[N].web_url
    optional    string    body    User homepage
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
    optional    object    body    Reviewer entity list
  --reviewers.[N].avatar_path
    optional    string    body    User profile picture path
  --reviewers.[N].avatar_url
    optional    string    body    User profile picture URL
  --reviewers.[N].email
    optional    string    body    User email
  --reviewers.[N].error_message
    optional    string    body    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  --reviewers.[N].id
    optional    integer    body    **Definition**
    User ID.
  --reviewers.[N].name
    optional    string    body    **Definition**
    Username.
  --reviewers.[N].name_cn
    optional    string    body    Username (CN)
  --reviewers.[N].nick_name
    optional    string    body    User alias
  --reviewers.[N].service_license_status
    optional    integer    body    Service-level permission status. 0: disabled; 1: enabled
  --reviewers.[N].state
    optional    string    body    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  --reviewers.[N].tenant_name
    optional    string    body    Tenant name
  --reviewers.[N].username
    optional    string    body    **Definition**
    Username.
  --reviewers.[N].web_url
    optional    string    body    User homepage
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
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "append_reviewer_ids": [
      {}
    ],
    "append_reviewers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "approval_required_approvers": 1,
    "approval_required_reviewers": 1,
    "approver_ids": [
      {}
    ],
    "approvers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "assignees": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "id": "value",
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "reviewers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "target": "value",
    "target_type": "value"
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
