# ShowActualHeadPipeline

This API is used to obtain the latest pipeline associated with a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/actual-head-pipeline`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
