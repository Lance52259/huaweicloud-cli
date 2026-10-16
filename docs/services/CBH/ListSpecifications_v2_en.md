# ListSpecifications

This API is used to query CBH instance specifications.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/specification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    query    This API is used to query what action is performed for the CBH instance specifications.
    - create: queries the specifications of CBH instances that can be created.
    - update: queries the specifications of a CBH instance that can be modified.
  --spec_code
    optional    string    query    CBH instance specifications. This parameter is mandatory when **action** is set to **update**.
```

## Examples

```bash
hcloud CBH ListSpecifications/v2 --cli-profile=profileName --project_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].resource_spec_code
    string    CBH instance specification name.
  [N].ecs_system_data_size
    integer    CBH instance system disk size, in GB.
  [N].cpu
    integer    The number of CPU cores of a CBH instance.
  [N].ram
    integer    The memory (GB) of the CBH instance.
  [N].asset
    integer    The number of assets for the CBH instance.
  [N].connection
    integer    The maximum number of concurrent connections for a CBH instance.
  [N].type
    string    CBH instance specification type.
    - **basic**: Standard edition
    - **enhance**: Professional edition
  [N].data_disk_size
    number    Size of the data disk for the CBH instance, in TB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "asset": 10,
    "connection": 10,
    "cpu": 4,
    "data_disk_size": 1,
    "ecs_system_data_size": 10,
    "ram": 8,
    "resource_spec_code": "cbh.basic.xxx",
    "type": "basic"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
