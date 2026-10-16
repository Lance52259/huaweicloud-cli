# ModifyEpsQuota

This API is used to modify enterprise project quotas.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/enterprise-projects/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --eps_quotas.[N].enterprise_projects_id
    required    string    body    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --eps_quotas.[N].instance_quota
    optional    integer    body    **Definition**:
    Instance quota. Value range: number of created instances to 100,000.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --eps_quotas.[N].ram_quota
    optional    integer    body    **Definition**:
    Memory quota, in GB. Value range: used memory to 2,147,483,646.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --eps_quotas.[N].vcpus_quota
    optional    integer    body    **Definition**:
    CPU quota. Value range: used CPU cores to 2,147,483,646.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --eps_quotas.[N].volume_quota
    optional    integer    body    **Definition**:
    Storage quota, in GB. Value range: used storage to 2,147,483,646.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "eps_quotas": [
      {
        "enterprise_projects_id": "value",
        "instance_quota": 1,
        "ram_quota": 1,
        "vcpus_quota": 1,
        "volume_quota": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
