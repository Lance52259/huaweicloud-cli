# StartRemoteMirrorSynchronization

This API is used to start repository image synchronization.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/remote-mirror`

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
  --endpoint_uuid
    optional    string    body    **Definition**:
    Endpoint UUID
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --force_fetch
    optional    boolean    body    **Definition**:
    Force sync
    **Constraints**:
    N/A
    **Value range**:
    - true: forcible sync
    - false: non-forcible synchronization
    **Default value**:
    N/A
  --password
    optional    string    body    **Definition**:
    Password (Base64 encoding required)
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --username
    optional    string    body    **Definition**:
    Username (Base64 encoding required)
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "endpoint_uuid": "value",
    "force_fetch": true,
    "password": "value",
    "username": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo StartRemoteMirrorSynchronization/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jid": "09a56216-cb37-494c-b314-d88dc6c9ff57"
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
