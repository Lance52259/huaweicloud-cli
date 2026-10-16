# ShowEcsQuota

Check whether the ECS specifications can be used for the CBH instance in the selected region.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/ecs-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    query    AZ name.
    
    For details, see "Obtaining AZs Where CBH Is Available."
  --resource_spec_code
    required    string    query    ID of the specification of the CBH instance to be created, for example:
    - **cbh.basic.10**: Standard edition - Asset 10
    - **cbh.enhance.10**: Professional edition - Asset 10
    
    For details, see "Querying CBH Instance Specifications."
```

## Examples

```bash
hcloud CBH ShowEcsQuota/v2 --cli-profile=profileName --project_id=value --availability_zone=value --resource_spec_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status_v6
    string    Status of CBH specifications that support IPv6.
    - **sellout**: sold out.
    - **normal**: in normal commercial use.
  status
    string    Status of CBH specifications.
    - **sellout**: sold out.
    - **normal**: in normal commercial use.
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
