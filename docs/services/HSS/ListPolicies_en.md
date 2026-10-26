# ListPolicies

This API is used to query the server policy list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    query    agent ID
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].group_id
    string    Policy group ID
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].feature_name
    string    Feature name
  data_list.[N].policy_category
    string    Policy type
  data_list.[N].policy_status
    string    **Definition**
    Policy application status.
    **Constraints**
    N/A
    **Range**
    The agent statuses are divided into two types:
    - **not_applied**: not applied
    - **protection_degradation_not_applied**: Protection degradation is not applied.
    - **processing**: being applied
    - **applied**: applied
    **Default Value**
    N/A
  total_num
    integer    Total number of policies
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "feature_name": "assetmanage_collect",
      "group_id": "fcf8097f-2b6e-3eab-89cb-62d125ad6417",
      "policy_category": "Asset",
      "policy_id": "34b4f91f-8480-4c17-a06e-cf5dac7c82dd",
      "policy_name": "Asset discovery",
      "policy_status": "applied"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
