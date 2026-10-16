# ModifyEpsQuotas

This API is used to modify enterprise project quotas.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/enterprise-projects/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --quotas.[N].enterprise_project_id
    required    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --quotas.[N].quota.instance
    optional    integer    body    **Definition**
    Instance quota.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --quotas.[N].quota.ram
    optional    integer    body    **Definition**
    RAM quota.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --quotas.[N].quota.vcpus
    optional    integer    body    **Definition**
    vCPU quota.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDBforNoSQL ModifyEpsQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ModifyEpsQuotas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "quotas": [
      {
        "enterprise_project_id": "value",
        "quota": {
          "instance": 1,
          "ram": 1,
          "vcpus": 1
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ModifyEpsQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
