# ModifyEpsQuota

This API is used to modify enterprise project quotas.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/enterprise-projects/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eps_quotas": [
      {
        "enterprise_projects_id": "",
        "instance_quota": 1000,
        "ram_quota": 200000,
        "vcpus_quota": 150000,
        "volume_quota": 200000
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ModifyEpsQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
