# ListSecurityCheckClusterReports

This API is used to query the security check report list of a cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/security-check/containers/cluster-reports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_category
    optional    string    query    **Definition**
    Cluster type
    **Constraints**
    N/A
    **Range**
    - **CCE**: CCE standard clusters
    - **Turbo**: CCE Turbo clusters
    
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --cluster_name
    optional    string    query    **Definition**
    Cluster name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - Security: No risks.
    - Insecurity: There are risks.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListSecurityCheckClusterReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSecurityCheckClusterReports --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_category": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "severity": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListSecurityCheckClusterReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of clusters
    **Range**
    N/A
  data_list.[N].report_id
    string    **Definition**
    Health check report ID
    **Range**
    N/A
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name
    **Range**
    N/A
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID
    **Range**
    N/A
  data_list.[N].cluster_category
    string    **Definition**
    Cluster type
    **Range**
    - **CCE**: CCE standard clusters
    - **Turbo**: CCE Turbo clusters
  data_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - Security: No risks.
    - Insecurity: There are risks.
  data_list.[N].local_image_vul_num
    integer    **Definition**
    Number of local image vulnerabilities.
    **Range**
    N/A
  data_list.[N].risk_config_num
    integer    **Definition**
    Number of baseline risks.
    **Range**
    N/A
  data_list.[N].privileged_container_num
    integer    **Definition**
    Number of privileged container alarms.
    **Range**
    N/A
  data_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_category": "CCE",
      "cluster_id": "43411c30-450b-11f0-a624-0251b7",
      "cluster_name": "clusterName",
      "local_image_vul_num": 1,
      "privileged_container_num": 0,
      "report_id": "288d4f2e-8c4e-438a-8c14-be350a",
      "risk_config_num": 0,
      "scan_time": 1755505273836,
      "severity": "Insecurity"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
