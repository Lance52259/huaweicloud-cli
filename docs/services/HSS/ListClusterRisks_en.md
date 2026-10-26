# ListClusterRisks

This API is used to query the cluster risk list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/cluster/risks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    optional    string    query    Cluster ID.
  --cluster_name
    optional    string    query    Cluster name.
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --risk_category
    optional    string    query    Risk types, which are as follows:
      - control_plane: control plane
      - access_control: access control
      - network
      - workload
      - secrets: Key management
      - node_escape
  --risk_level
    optional    string    query    Risk level. The options are as follows:
      - high
      - medium
      - low
      - tips
  --risk_name
    optional    string    query    Risk name
  --risk_status
    optional    string    query    Risk status. If this parameter is not transferred, all data is queried. The options are as follows:
      - risky
  --risk_type
    optional    string    query    Service type. Its value can be:
      - risk_assessment: risk assessment
      - benchmark: security compliance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterRisks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterRisks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "risk_category": "value",
    "risk_level": "value",
    "risk_name": "value",
    "risk_status": "value",
    "risk_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of cluster risk lists
  data_list.[N].risk_id
    string    Risk ID
  data_list.[N].risk_name
    string    Risk
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].cluster_name
    string    Cluster Name
  data_list.[N].risk_level
    string    Risk level, including:
      - high
      - medium
      - low
      - tips
  data_list.[N].risk_category
    string    Risk types, which are as follows:
      - control_plane: control plane
      - access_control
      - network
      - workload
      - secrets: key management
      - node_escape
  data_list.[N].risk_num
    integer    Risks
  data_list.[N].last_scan_time
    integer    Last Scan Time
  data_list.[N].description
    string    Risk description
  data_list.[N].remediation
    string    Risk handling suggestions
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "description": "some risk description.",
      "last_scan_time": 1745311451000,
      "remediation": "some risk remediation.",
      "risk_category": "access_control",
      "risk_id": "C-0035",
      "risk_level": "high",
      "risk_name": "RBAC enabled",
      "risk_num": 7
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
