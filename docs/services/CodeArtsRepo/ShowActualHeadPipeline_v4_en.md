# ShowActualHeadPipeline

This API is used to obtain the latest pipeline associated with a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/actual-head-pipeline`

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
hcloud CodeArtsRepo ShowActualHeadPipeline/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    integer    Pipeline ID
  data.web_url
    string    Pipeline link
  data.sha
    string    commit id
  data.ref
    string    Branch
  data.status
    string    Pipeline status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  data.created_at
    string    Pipeline creation time
  data.updated_at
    string    Pipeline update time
  data.started_at
    string    Pipeline start time
  data.finished_at
    string    Pipeline end time
  data.repository_id
    integer    Repository ID
  data.is_invalid
    boolean    Whether the pipeline is invalid
  data.type
    string    Pipeline type. MERGE REQUEST indicates that the pipeline is triggered by an MR
  data.stages.[N].id
    integer    Stage ID
  data.stages.[N].repository_id
    integer    Repository ID
  data.stages.[N].pipeline_id
    integer    Pipeline ID
  data.stages.[N].name
    string    Stage name
  data.stages.[N].sort_id
    integer    Phase sequence ID
  data.stages.[N].status
    string    Stage status. pending: queuing; running: running; success: successful; failed: failed; canceled: canceled; skipped: skipped; and timedout: timed out
  data.is_latest
    boolean    The latest pipeline or not.
  data.trigger_user
    string    Triggered user
  data.all_job_finished
    boolean    Whether all jobs are complete
  is_valid
    boolean    Whether the latest commit has a corresponding pipeline
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "all_job_finished": true,
    "created_at": "2024-12-12T20:47:46+08:00",
    "finished_at": "2024-12-12T20:47:47+08:00",
    "id": 8125,
    "is_invalid": null,
    "is_latest": true,
    "ref": "master",
    "repository_id": 2111976239,
    "sha": "5167228a3d13f9d59f969104c6fc4dbb38f7b5cc",
    "stages": [
      {
        "id": 12625,
        "name": "CodeArtsCheck",
        "pipeline_id": 8125,
        "repository_id": 2111976239,
        "sort_id": null,
        "status": "failed"
      }
    ],
    "started_at": "2024-12-12T20:47:47+08:00",
    "status": "failed",
    "trigger_user": null,
    "type": "MERGE REQUEST",
    "updated_at": "2024-12-12T20:47:47+08:00",
    "web_url": "https://example.com/72271b5446614062a01b8be944c9f372/hxb11222/pipelines/8125"
  },
  "is_valid": true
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
