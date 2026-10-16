# ListRepositoryReviewAuthors

This API is used to obtain the reviewer list of review comments in the repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/review-authors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --noteable_type
    required    string    query    **Definition**
    Comment type.
    **Range**
    - Commit: indicates commit.
    - MergeRequest: indicates MR.
  --resolved_status
    required    string    query    **Definition**
    Handling status.
    **Range**
    - resolved: indicates the resolved status.
    - unresolved: indicates the unresolved status.
    - all: indicates all handling statuses.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --reviewers_filter
    optional    string    query    **Definition**
    Filter comments by reviewer name or username.
```

## Examples

1. Run `hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "noteable_type": "value",
    "offset": 1,
    "resolved_status": "value",
    "reviewers_filter": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryReviewAuthors/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9124,
    "name": "dev_test",
    "name_cn": "dev_test",
    "nick_name": "dev",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": ""
  }
]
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
