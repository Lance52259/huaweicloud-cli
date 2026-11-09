# ShowMergeableStateOuter

This API is used to obtain the status of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/mergeable-state-out`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowMergeableStateOuter/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  merge_request_id
    integer    **Definition**
    MR ID.
  state
    boolean    **Definition**
    Mergeable status of an MR.
    **Constraints**
    - true: an MR can be merged.
    - false: an MR cannot be merged.
  conflict_passed
    boolean    **Definition**
    Whether the MR conflict gate passes the check.
    **Constraints**
    - true: no conflict exists.
    - false: conflicts exist.
  non_ff_passed
    boolean    **Definition**
    Whether to rebase an MR.
    **Constraints**
    - true: not to rebase the MR.
    - false: rebase the MR.
  merged_by_user_passed
    boolean    **Definition**
    Whether the current user has the permission to merge the current MR.
    **Constraints**
    - true: user has the permission to merge the MR.
    - false: user does not have the permission to merge the MR.
  work_in_progress_passed
    boolean    **Definition**
    Whether the MR WIP gate check is passed.
    **Constraints**
    - true: non-WIP status.
    - false: WIP status.
  resolve_discussion_passed
    boolean    **Definition**
    Whether the MR review comment gate check is passed.
    **Constraints**
    - true: review comment gate check is passed.
    - false: review comment gate check is not passed.
  ci_state_passed
    boolean    **Definition**
    Whether the MR pipeline gate is passed.
    **Constraints**
    - true: the MR pipeline gate is passed.
    - false: the MR pipeline gate is not passed.
  merge_by_self_passed
    boolean    **Definition**
    Whether the current user has the permission to merge the self-created MR.
    **Constraints**
    - true: An MR that is not self-created can be merged.
    - false: A self-created MR cannot be merged.
  can_force_merge
    boolean    **Definition**
    Whether the current user can forcibly merge the current MR.
    **Constraints**
    - true: user can forcibly merge the MR.
    - false: user cannot forcibly merge the MR.
  vote_passed
    boolean    **Definition**
    Whether the MR scoring gate check is passed.
    **Constraints**
    - true: the scoring gate check is passed.
    - false: the scoring gate check is not passed.
  e2e_check_passed
    boolean    **Definition**
    Whether the gate check indicating an MR must be associated with CodeArts Req is passed.
    **Constraints**
    - true: the gate check indicating an MR must be associated with CodeArts Req is passed.
    - false: the gate check indicating an MR must be associated with CodeArts Req is not passed.
  all_issues_passed
    boolean    **Definition**
    Whether the gate check for all E2E ticket number verification of an MR is passed.
    **Constraints**
    - true: the gate check for all E2E ticket number verification of an MR is passed.
    - false: the gate check for all E2E ticket number verification of an MR is not passed.
  only_one_issue_passed
    boolean    **Definition**
    Whether the gate check indicating an MR can only be associated with one ticket number is passed.
    **Constraints**
    - true, the gate check indicating an MR can only be associated with one ticket number is passed.
    - false, the gate check indicating an MR can only be associated with one ticket number is not passed.
  approval_reviewers_required_passed
    boolean    **Definition**
    Whether the gate check for an MR review is passed.
    **Constraints**
    - true: the gate check for an MR review is passed.
    - false: MR review gate check is not passed.
  approval_approvers_required_passed
    boolean    **Definition**
    Whether an MR approving gate check is passed.
    **Constraints**
    - true: MR approving gate check is passed.
    - false: MR approving gate check is not passed.
  evaluation_passed
    boolean    **Definition**
    Whether the MR score evaluation gate check is passed.
    **Constraints**
    - true: the MR score evaluation gate check is passed.
    - false: the MR score evaluation gate check is not passed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_issues_passed": true,
  "approval_approvers_required_passed": true,
  "approval_reviewers_required_passed": true,
  "can_force_merge": true,
  "ci_state_passed": true,
  "conflict_passed": true,
  "e2e_check_passed": true,
  "evaluation_passed": true,
  "merge_by_self_passed": true,
  "merge_request_id": 1,
  "merged_by_user_passed": true,
  "non_ff_passed": true,
  "only_one_issue_passed": true,
  "resolve_discussion_passed": true,
  "state": true,
  "vote_passed": true,
  "work_in_progress_passed": true
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000002",
  "error_msg": "Recognize authentication information failed."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
