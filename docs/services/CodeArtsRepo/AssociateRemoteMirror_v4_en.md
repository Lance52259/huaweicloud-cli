# AssociateRemoteMirror

This API is used to associate a common repository with a remote image.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/remote-mirror/associate`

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
  --url
    optional    string    body    **Definition:**
    Image address.
```

## Examples

```bash
hcloud CodeArtsRepo AssociateRemoteMirror/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "endpoint_uuid": null,
  "id": 12439,
  "is_private": false,
  "last_error": null,
  "last_successful_update_at": "2025-04-24T20:04:44+08:00",
  "last_update_at": "2025-04-24T20:04:44+08:00",
  "mirroring_enabled": false,
  "number_of_failures": null,
  "repository_id": 2112029391,
  "update_status": "finished",
  "url": "https://example.com/0379d2da2bae4c38b3d2fbbdb6f2a3f2/test.git"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000002",
  "error_msg": "Recognize authentication information failed."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401001",
  "error_msg": "No access permission."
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
