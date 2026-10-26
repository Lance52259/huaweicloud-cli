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
