# ShowRemoteMirror

This API is used to obtain repository image details.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/remote-mirror`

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
hcloud CodeArtsRepo ShowRemoteMirror/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    Repository image configuration ID.
  repository_id
    integer    **Definition**
    Repository ID.
  update_status
    string    **Definition**
    Synchronization status.
  last_update_at
    string    **Definition**
    Last modification time.
  url
    string    **Definition**
    Image address.
  last_successful_update_at
    string    **Definition**
    Last successful synchronization time.
  number_of_failures
    integer    **Definition**
    Number of synchronization failures.
  mirroring_enabled
    boolean    **Definition**
    Enable scheduled synchronization.
  is_private
    boolean    **Definition**
    Private image.
  endpoint_uuid
    string    **Definition**
    Endpoint UUID.
  last_error
    string    **Definition**
    Last failure information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_uuid": null,
  "id": 11887,
  "is_private": false,
  "last_error": "{\"msg\":\"exit status 128\",\"code\":\"7\"}",
  "last_successful_update_at": "2024-12-27T04:15:00+08:00",
  "last_update_at": "2024-12-27T18:52:21+08:00",
  "mirroring_enabled": false,
  "number_of_failures": 1,
  "repository_id": 2111985337,
  "update_status": "failed",
  "url": "https://example.com/foo/bar.git"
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
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Repository Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
