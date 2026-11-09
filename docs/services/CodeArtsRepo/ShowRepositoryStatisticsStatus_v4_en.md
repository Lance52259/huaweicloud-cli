# ShowRepositoryStatisticsStatus

This API is used to obtain the status of the repository statistics task.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/statistics-status`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryStatisticsStatus/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  can_statistics
    boolean    **Definition**
    Can be statistically calculated or not.
    **Range**
    - true: yes.
    - false: no.
  reason
    integer    **Definition**
    Can be statistically calculated or not.
    **Range**
    - 0: user triggers and repository triggers are not used up.
    - 1: repository triggers are used up.
    - 2: user triggers are used up.
    - 3: user triggers and repository triggers are used up.
  event.id
    integer    **Definition**
    Statistics ID.
    **Default Value**
    N/A
  event.user_id
    integer    **Definition**
    User ID.
    **Default Value**
    N/A
  event.project_id
    integer    **Definition**
    Repository ID.
    **Default Value**
    N/A
  event.branch
    string    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes.
    **Default Value**
    N/A
  event.status
    string    **Definition**
    Statistics status.
    **Default Value**
    **0**
  event.stat_date
    string    **Definition**
    Statistics time.
  event.created_at
    string    **Definition**
    Statistics creation time.
  event.updated_at
    string    **Definition**
    Statistics update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_statistics": false,
  "event": {
    "branch": "branch_bb453f4359fc",
    "created_at": "2025-06-04T16:14:29+08:00",
    "id": 0,
    "project_id": 0,
    "stat_date": "20250604",
    "status": "status_6a687650fc63",
    "updated_at": "2025-06-04T16:14:29+08:00",
    "user_id": 0
  },
  "reason": 0
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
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
