# ShowMergeRequest

Obtaining Warehouse Combination Request Details

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_id}}/merge_request/{{merge_request_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --merge_request_id
    required    integer    path    Combination request ID.
  --repository_id
    required    integer    path    Warehouse Short ID
```

## Examples

```bash
hcloud CodeArtsRepo ShowMergeRequest/v3 --cli-profile=profileName --merge_request_id=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.approval_merge_request_approvers.[N].id
    number    User ID
  result.approval_merge_request_approvers.[N].name
    string    User Name
  result.approval_merge_request_approvers.[N].nick_name
    string    Nickname of the user.
  result.approval_merge_request_approvers.[N].state
    string    Status
  result.approval_merge_request_approvers.[N].username
    string    User iamId
  result.author.id
    number    User ID.
  result.author.name
    string    User Name
  result.author.state
    string    Status
  result.author.username
    string    User iamId
  result.author.name_cn
    string    Chinese name
  result.author.avatar_url
    string    Profile picture URL.
  result.author.email
    string    email box
  result.closed_at
    string    Closing time
  result.created_at
    string    Creation Time
  result.description
    string    Combination Request Description
  result.devcloud_source_branch
    string    Source Branch
  result.id
    number    Combination request ID.
  result.iid
    number    Sequence number of a combination request in the current warehouse.
  result.is_source_branch_exist
    boolean    Whether the source branch exists
  result.merge_request_assignee_list.[N].id
    number    User ID.
  result.merge_request_assignee_list.[N].name
    string    User Name
  result.merge_request_assignee_list.[N].state
    string    Status
  result.merge_request_assignee_list.[N].username
    string    User iamId
  result.merge_request_diff.base_commit_sha
    string    Submitting a Base
  result.merge_request_diff.commits_count
    number    Number of Submitted SMs
  result.merge_request_diff.created_at
    string    Created
  result.merge_request_diff.head_commit_sha
    string    Submitting the head
  result.merge_request_diff.merge_request_id
    number    Combination request ID.
  result.merge_request_diff.start_commit_sha
    string    Start Submission
  result.merge_request_diff.updated_at
    string    Update time.
  result.merge_status
    string    Can Be Merged?
  result.source_branch
    string    Source Branch
  result.state
    string    Combination Request Status
  result.target_branch
    string    Target Branch
  result.title
    string    Title
  result.updated_at
    string    Update time.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "approval_merge_request_approvers": [
      {
        "id": 7513,
        "name": "emily",
        "nick_name": "emily",
        "state": "optional",
        "username": "0c1de3e61c80d56b1f7dc01164788784"
      },
      {
        "id": 7745,
        "name": "lmptest02",
        "nick_name": "lmptest02",
        "state": "optional",
        "username": "2ef8c2c835424e988ff33a8339ee1cb4"
      }
    ],
    "author": {
      "id": 6879,
      "name": "devcloud_codehub_s00346094_01",
      "state": "active",
      "username": "e0c068bf68c44bfab87b763ff85da277"
    },
    "closed_at": "2021-12-08T16:34:50.000+08:00",
    "created_at": "2021-12-08T16:34:49.000+08:00",
    "description": "merge \"branch123\" into \"master\"\nCreate the dsadsad11 file.",
    "devcloud_source_branch": "branch123",
    "id": 6670,
    "iid": 1,
    "is_source_branch_exist": true,
    "merge_request_assignee_list": [
      {
        "id": 6743,
        "name": "Flying snow in June",
        "state": "active",
        "username": "a618e34bd5704be3ae3395dfede06041"
      },
      {
        "id": 6747,
        "name": "General administrator account",
        "state": "active",
        "username": "42dd0277cfb048dea856e4ee352e937d"
      }
    ],
    "merge_request_diff": {
      "base_commit_sha": "6e90282f6334433a9fe3be809a7c1eed1afbf10b",
      "commits_count": 2,
      "created_at": "2021-12-09T11:20:58.000+08:00",
      "head_commit_sha": "715fc146292edc31a588fbc74349a2b8d18dbc27",
      "merge_request_id": 6670,
      "start_commit_sha": "02f0482056d3b949699eb69683914466c84529af",
      "updated_at": "2021-12-09T11:20:58.000+08:00"
    },
    "merge_status": "unchecked",
    "source_branch": "branch123",
    "state": "opened",
    "target_branch": "master",
    "title": "tesafrds.",
    "updated_at": "2021-12-09T11:21:02.000+08:00"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
