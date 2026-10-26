# ShowEpsRemainingQuota

This API is used to query the remaining quota of enterprise projects.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-projects/remaining-quotas`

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
  --eps_tags.[N]
    required    array<string>    body    Enterprise project IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eps_tags": [
      {}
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
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eps_remaining_quotas.[N].eps_tag
    string    **Definition**:
    Enterprise project ID.
    **Range**:
    N/A
  eps_remaining_quotas.[N].instance_eps_quota
    integer    **Definition**:
    Instance quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].cpu_eps_quota
    integer    **Definition**:
    CPU quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].mem_eps_quota
    integer    **Definition**:
    Memory quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].volume_eps_quota
    integer    **Definition**:
    Storage space quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].instance_eps_remaining_quota
    integer    **Definition**:
    Remaining instance quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].cpu_eps_remaining_quota
    integer    **Definition**:
    Remaining CPU quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].mem_eps_remaining_quota
    integer    **Definition**:
    Remaining memory quota.
    **Range**:
    N/A
  eps_remaining_quotas.[N].volume_eps_remaining_quota
    integer    **Definition**:
    Remaining storage quota.
    **Range**:
    N/A
  job_id
    string    **Definition**:
    Job ID.
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Number of returned enterprise projects.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eps_quota_remaining": [
    {
      "cpu_eps_quota": -1,
      "cpu_eps_remaining_quota": 2147483647,
      "eps_tag": "0",
      "instance_eps_quota": -1,
      "instance_eps_remaining_quota": 2147483647,
      "mem_eps_quota": -1,
      "mem_eps_remaining_quota": 2147483647,
      "volume_eps_quota": -1,
      "volume_eps_remaining_quota": 2147483647
    }
  ],
  "job_id": "7328736d-267e-4969-8202-1be71579406e",
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
