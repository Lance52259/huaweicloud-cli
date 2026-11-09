# ListLatestPipelineJobs

This API is used to obtain the latest tasks associated with CodeArts Pipeline.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/pipelines/{{pipeline_id}}/latest-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --pipeline_id
    required    integer    path    **Definition**
    Pipeline ID.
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
hcloud CodeArtsRepo ListLatestPipelineJobs/v4 --cli-profile=profileName --pipeline_id=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Pipeline ID
  status
    string    Pipeline status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  stages.[N].id
    integer    Stage ID
  stages.[N].name
    string    Stage name
  stages.[N].sort_id
    integer    Stage sequence ID
  stages.[N].status
    string    Stage status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  stages.[N].jobs.[N].id
    integer    Task ID
  stages.[N].jobs.[N].sha
    string    Commit ID
  stages.[N].jobs.[N].ref
    string    Branch
  stages.[N].jobs.[N].status
    string    Stage status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  stages.[N].jobs.[N].name
    string    Job name
  stages.[N].jobs.[N].target_url
    string    Task link
  stages.[N].jobs.[N].created_at
    string    Creation time
  stages.[N].jobs.[N].updated_at
    string    Update time.
  stages.[N].jobs.[N].started_at
    string    Start time
  stages.[N].jobs.[N].finished_at
    string    End time
  stages.[N].jobs.[N].third_build_id
    string    ID of a task in the build system
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 6,
  "stages": [
    {
      "id": 8125,
      "jobs": [
        {
          "created_at": "2025-05-17T11:02:25+08:00",
          "finished_at": "2025-05-17T11:02:56+08:00",
          "id": 31930,
          "name": "Task 1.",
          "ref": "dev",
          "sha": "1c46c505c84853887efe2ea9ea02a1333bae2237",
          "started_at": "2025-05-17T11:02:25+08:00",
          "status": "success",
          "target_url": "https://example.com/cicd/project/72271b5446614062a01b8be944c9f372/pipeline/detail/724cb378007d4303b91f85161f67d6b0/c9cfdc8b918e44c09ad1cdd8c6b13c78\"",
          "third_build_id": "0ede266890ddd33cff76da30090b9780",
          "updated_at": "2025-05-17T11:02:56+08:00"
        }
      ],
      "name": "external",
      "sort_id": null,
      "status": "success"
    }
  ],
  "status": "success"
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
