# ShowAverageEvaluation

This API is used to obtain the average rating of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/average-evaluation`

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
hcloud CodeArtsRepo ShowAverageEvaluation/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "average_evaluation_level": 4,
  "custom_evaluations": null,
  "evaluations": [
    {
      "content": 5,
      "created_at": "2025-06-20T19:10:59.028+08:00",
      "id": 119953,
      "level": 5,
      "merge_request_id": 3302539,
      "updated_at": "2025-06-20T19:10:59.028+08:00",
      "user": {
        "avatar_path": null,
        "avatar_url": "https://example.com/w3lab/rest/yellowpage/face/example_name/120",
        "email": "example_name_nobody@example.com",
        "id": 223385,
        "name": "example_name",
        "name_cn": "example_name example_name",
        "nick_name": null,
        "state": "active",
        "tenant_name": null,
        "username": "example_name",
        "web_url": "https://example.com/example_name"
      }
    }
  ],
  "merge_request_id": 3302539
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
