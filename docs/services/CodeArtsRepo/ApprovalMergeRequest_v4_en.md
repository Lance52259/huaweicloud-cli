# ApprovalMergeRequest

This API is used to review a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/approval`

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
  --action_type
    optional    string    body    **Definition**
    Approving/Review.
    - approve: approving passed
    - reject: approving failed
    - complete: review passed
    - reset: reset approving or review result
  --approver_comment
    optional    string    body    **Definition**
    Approving remarks.
    **Range**
    N/A.
```

## Examples

1. Run `hcloud CodeArtsRepo ApprovalMergeRequest/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ApprovalMergeRequest/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_type": "value",
    "approver_comment": "value"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo ApprovalMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approver_comment": "",
  "avatar_url": "",
  "email": "",
  "has_permission": true,
  "id": 10311,
  "name": "dev1",
  "name_cn": "Test account 1",
  "nick_name": "dev1_nick",
  "state": "optional",
  "tenant_name": "example_name",
  "updated_at": "2025-04-27T19:35:16.708+08:00",
  "username": "dev2"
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
