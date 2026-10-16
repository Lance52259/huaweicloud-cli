# RunQueryInstance

This API is used to query detailed information about a specified instance.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/{{instance_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_name
    required    string    path    Instance name.
```

## Examples

```bash
hcloud ImageSearch RunQueryInstance/v1 --cli-profile=profileName --project_id=value --instance_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Model name or domain name.
  desc
    string    Description
  registerDate
    integer    Registration time.
  expiredDate
    integer    Expiration time. **-1** indicates that an instance will never expire.
  level
    integer    Specifications, that is, the image quantity in an instance. The default value is **30000000**.
  tags.[N]
    array<string>    Custom image tag.
  status
    string    Instance status. The options are as follows:  - **NORMAL** - **ARREARAGE** - **CREATION** - **CREATION_FAILD** - **DELETING** - **DELETING_FAILED** - **ABNORMAL**
  instanceName
    string    Instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desc": "register service for instance test.",
  "domain": "model description",
  "expiredDate": 1530848365207,
  "instanceName": "test-instance",
  "level": 30000000,
  "registerDate": 1529377136279,
  "status": "NORMAL",
  "tags": [
    "tag1",
    "tag2"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.0004",
  "error_msg": "The authentication token is abnormal."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
