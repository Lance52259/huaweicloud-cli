# UpdateTenantStatus

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/services/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --effect
    optional    integer    body    -
  --resources.[N].resourceInfos.[N].resourceId
    optional    string    body    -
  --resources.[N].resourceInfos.[N].resourceType
    optional    string    body    -
  --resources.[N].tenantId
    optional    string    body    -
  --scene
    optional    string    body    -
  --status
    optional    integer    body    -
```

## Examples

1. Run `hcloud MPC UpdateTenantStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC UpdateTenantStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "effect": 1,
    "resources": [
      {
        "resourceInfos": [
          {
            "resourceId": "value",
            "resourceType": "value"
          }
        ],
        "tenantId": "value"
      }
    ],
    "scene": "value",
    "status": 1
  }
}
```

```bash
hcloud MPC UpdateTenantStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobId
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
