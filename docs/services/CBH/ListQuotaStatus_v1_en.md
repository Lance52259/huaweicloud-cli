# ListQuotaStatus

This API is used to obtain the details about the specifications and AZ of the selected ECS so as to determine whether the ECS can be used.

- Service: CBH (CBH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cbs/instance/ecs-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    query    AZ of the CBH instance being created. 
    You can view [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint).
  --resource_spec_code
    required    string    query    CBH instance specification ID. 
    - **cbh.basic.50**: Standard edition/50 assets.
    - **cbh.enhance.50**: Professional edition/50 assets.
    For more details, see [CBH Instance Editions](https://support.huaweicloud.com/intl/en-us/cbh_faq/cbh_03_0025.html).
```

## Examples

```bash
hcloud CBH ListQuotaStatus/v1 --cli-profile=profileName --project_id=value --availability_zone=value --resource_spec_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status_v6
    string    Status of ECSs that support IPv6 addresses. 
    - **sellout**: The type of ECS is sold out.
    - **normal**: The type of ECS is in commercial use.
    - **abandon** The type of ECS is discontinued (not displayed on the console).
  status
    string    Status of ECSs. 
    - **sellout**: The type of ECS is sold out.
    - **normal**: The type of ECS is in commercial use.
    - **abandon** The type of ECS is discontinued (not displayed on the console).
  eip_quota
    integer    ECS quota. By default, null is returned.
  quota
    integer    Remaining CBH quota. By default, null is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "normal",
  "status_v6": "sellout"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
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
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
