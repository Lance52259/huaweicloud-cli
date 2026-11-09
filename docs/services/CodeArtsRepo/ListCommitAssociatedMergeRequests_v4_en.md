# ListCommitAssociatedMergeRequests

This API is used to obtain the MR associated with the commit.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/commits/{{sha}}/merge-requests`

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
  --sha
    required    string    path    **Definition**
    Commit ID.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1,
    "sha": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListCommitAssociatedMergeRequests/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    MR ID.
  [N].iid
    integer    **Definition**
    MR No.
  [N].title
    string    **Definition**
    MR title.
  [N].description
    string    **Definition**
    MR detailed description.
  [N].state
    string    **Definition**
    MR status.
  [N].created_at
    string    **Definition**
    Time when an MR was created.
  [N].updated_at
    string    **Definition**
    Time when an MR was last updated.
  [N].merged_by.id
    integer    **Definition**
    User ID.
  [N].merged_by.name
    string    **Definition**
    Username.
  [N].merged_by.username
    string    **Definition**
    Username.
  [N].merged_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].merged_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].merged_by.avatar_url
    string    User profile picture URL
  [N].merged_by.avatar_path
    string    User profile picture path
  [N].merged_by.email
    string    User email
  [N].merged_by.name_cn
    string    Username (CN)
  [N].merged_by.web_url
    string    User homepage
  [N].merged_by.nick_name
    string    User alias
  [N].merged_by.tenant_name
    string    Tenant name
  [N].merged_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].merged_at
    string    **Definition**
    Time when an MR was merged.
  [N].closed_by.id
    integer    **Definition**
    User ID.
  [N].closed_by.name
    string    **Definition**
    Username.
  [N].closed_by.username
    string    **Definition**
    Username.
  [N].closed_by.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].closed_by.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].closed_by.avatar_url
    string    User profile picture URL
  [N].closed_by.avatar_path
    string    User profile picture path
  [N].closed_by.email
    string    User email
  [N].closed_by.name_cn
    string    Username (CN)
  [N].closed_by.web_url
    string    User homepage
  [N].closed_by.nick_name
    string    User alias
  [N].closed_by.tenant_name
    string    Tenant name
  [N].closed_by.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].closed_at
    string    **Definition**
    Time when an MR was closed.
  [N].target_branch
    string    **Definition**
    MR target branch name.
  [N].source_branch
    string    **Definition**
    MR source branch name.
  [N].user_notes_count
    integer    **Definition**
    Number of review comments of an MR.
  [N].upvotes
    integer    **Definition**
    Number of positive scores of an MR.
  [N].downvotes
    integer    **Definition**
    Number of negative scores of an MR.
  [N].author.id
    integer    **Definition**
    User ID.
  [N].author.name
    string    **Definition**
    Username.
  [N].author.username
    string    **Definition**
    Username.
  [N].author.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  [N].author.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  [N].author.avatar_url
    string    User profile picture URL
  [N].author.avatar_path
    string    User profile picture path
  [N].author.email
    string    User email
  [N].author.name_cn
    string    Username (CN)
  [N].author.web_url
    string    User homepage
  [N].author.nick_name
    string    User alias
  [N].author.tenant_name
    string    Tenant name
  [N].author.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  [N].assignee.[N]
    array<object>    User information
  [N].source_repository_id
    integer    **Definition**
    Unique identifier of a source repository.
  [N].target_repository_id
    integer    **Definition**
    Unique identifier of a target repository.
  [N].labels.[N]
    array<string>    **Definition**
    List of labels associated with an MR.
  [N].work_in_progress
    boolean    **Definition**
    Whether an MR is in progress.
  [N].milestone.id
    integer    Milestone ID
  [N].milestone.iid
    integer    Milestone IID
  [N].milestone.repository_id
    integer    Repository ID.
  [N].milestone.title
    string    Milestone title
  [N].milestone.description
    string    Milestone description
  [N].milestone.state
    string    Status
  [N].milestone.created_at
    string    Creation time
  [N].milestone.updated_at
    string    Update time.
  [N].milestone.due_date
    string    Expiration time
  [N].milestone.start_date
    string    Start time
  [N].milestone.repository_path
    string    Repository path
  [N].milestone.web_url
    string    Homepage URL
  [N].merge_when_pipeline_succeeds
    boolean    **Definition**
    Whether to automatically merge the request when the CI/CD pipeline is successful.
  [N].merge_status
    string    **Definition**
    Merge status of an MR.
  [N].sha
    string    **Definition**
    Commit hash of an MR.
  [N].merge_commit_sha
    string    **Definition**
    Hash value of the merge commit.
  [N].discussion_locked
    boolean    **Definition**
    Whether the MR discussion is locked.
  [N].force_remove_source_branch
    boolean    **Definition**
    Whether the source branch is forcibly deleted.
  [N].should_remove_source_branch
    boolean    **Definition**
    Whether the source branch should be deleted.
  [N].allow_collaboration
    boolean    **Definition**
    Whether collaborators can participate.
  [N].allow_maintainer_to_push
    boolean    **Definition**
    Whether the maintainer can push code.
  [N].web_url
    string    **Definition**
    URL of an MR.
  [N].time_stats.time_estimate
    integer    Estimated MR time consumption
  [N].time_stats.total_time_spent
    integer    Total MR time consumption
  [N].time_stats.human_time_estimate
    string    Estimated MR manual time consumption
  [N].time_stats.human_total_time_spent
    string    Total MR manual time consumption
  [N].squash
    boolean    **Definition**
    Whether to squash commits into one when merging.
  [N].merge_request_type
    string    **Definition**
    MR type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "allow_collaboration": null,
  "allow_maintainer_to_push": null,
  "assignee": null,
  "author": {
    "error_message": null,
    "id": 9124,
    "name": "example_name",
    "name_cn": "c369c68f1ff84679b5a8ed904d8bff1c",
    "nick_name": null,
    "service_license_status": null,
    "state": "active",
    "tenant_name": null,
    "username": "c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "closed_at": "2025-05-21T12:03:32+08:00",
  "closed_by": null,
  "created_at": "2025-05-21T20:03:32+08:00",
  "description": "test",
  "discussion_locked": null,
  "downvotes": 0,
  "force_remove_source_branch": false,
  "id": 72674,
  "iid": 7,
  "labels": [
    "Bug",
    "bug"
  ],
  "merge_commit_sha": null,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_pipeline_succeeds": false,
  "merged_at": null,
  "merged_by": null,
  "milestone": null,
  "sha": "2ce8081da020a9bc394164925394b3de7609c7a0",
  "should_remove_source_branch": false,
  "source_branch": "ddd1",
  "source_repository_id": 2111983939,
  "squash": false,
  "state": "opened",
  "target_branch": "master",
  "target_repository_id": 2111983939,
  "time_stats": {
    "human_time_estimate": null,
    "human_total_time_spent": null,
    "time_estimate": null,
    "total_time_spent": 0
  },
  "title": "Create a file",
  "updated_at": "2025-06-17T23:30:02+08:00",
  "upvotes": 0,
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/7/mergedetail?source=ddd1\u0026target=master",
  "work_in_progress": false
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
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
