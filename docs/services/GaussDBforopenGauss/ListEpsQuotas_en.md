# ListEpsQuotas

This API is used to query enterprise project quotas.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-projects/quotas`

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
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. To obtain the value, see [Querying Enterprise Projects](#EN-US_TOPIC_0000002452302808).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    This parameter is not transferred for users who have not enabled the enterprise multi-project service.  If this parameter is not transferred for a user who has enabled the enterprise multi-project service, the value is the default enterprise project.
  --enterprise_project_name
    optional    string    query    **Definition**:
    Enterprise project name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0–2,147,483,647
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListEpsQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListEpsQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "enterprise_project_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListEpsQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eps_quotas.[N].enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].enterprise_project_name
    string    **Definition**:
    Enterprise project name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].instance_eps_quota
    integer    **Definition**:
    Instance quota.
    **Constraints**:
    N/A
    **Range**:
    -1 and (0,2147483647]. -1 indicates no limit.
    **Default Value**:
    N/A
  eps_quotas.[N].vcpus_eps_quota
    integer    **Definition**:
    EPS compute resource quota. The value -1 indicates no limit.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].ram_eps_quota
    integer    **Definition**:
    EPS memory resource quota, in GB. The value -1 indicates no limit.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].volume_eps_quota
    integer    **Definition**:
    Storage quota, in GB.
    **Constraints**:
    N/A
    **Range**:
    -1 and (0,2147483647]. -1 indicates no limit.
    **Default Value**:
    N/A
  eps_quotas.[N].instance_used
    integer    **Definition**:
    Number of instances used.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].vcpus_used
    integer    **Definition**:
    Used CPU quota.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].ram_used
    integer    **Definition**:
    Used memory quota, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  eps_quotas.[N].volume_used
    integer    **Definition**:
    Used storage quota, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eps_quotas": [
    {
      "enterprise_project_id": "2c049d98-3347-494f-8767-99af6b3aa5f0",
      "enterprise_project_name": "default",
      "instance_eps_quota": 100,
      "instance_used": 33,
      "ram_eps_quota": 20000,
      "ram_used": 19680,
      "vcpus_eps_quota": 1500,
      "vcpus_used": 1460,
      "volume_eps_quota": 100000,
      "volume_used": 8840
    },
    {
      "enterprise_project_id": "2c049d98-3347-494f-8767-99af6b3aa5f0",
      "enterprise_project_name": "11111",
      "instance_eps_quota": -1,
      "instance_used": 2,
      "ram_eps_quota": -1,
      "ram_used": 384,
      "vcpus_eps_quota": -1,
      "vcpus_used": 54,
      "volume_eps_quota": -1,
      "volume_used": 680
    },
    {
      "enterprise_project_id": "bd91e1eb-2e33-4f17-a8d4-05eb2c805781",
      "enterprise_project_name": "quota_at_gaussdbv5_test",
      "instance_eps_quota": -1,
      "instance_used": 1,
      "ram_eps_quota": -1,
      "ram_used": 1920,
      "vcpus_eps_quota": -1,
      "vcpus_used": 240,
      "volume_eps_quota": -1,
      "volume_used": 480
    }
  ],
  "total_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
