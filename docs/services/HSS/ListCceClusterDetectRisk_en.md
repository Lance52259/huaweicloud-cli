# ListCceClusterDetectRisk

This API is used to obtain container cluster risk information in batches.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/clusters/risks/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --cluster_id_list.[N]
    required    array<string>    body    Cluster ID list
  --detect_type
    optional    string    body    Query type. The options are as follows:
    - **image**: image risk
    - **baseline**: baseline risk
    - **vul**: vulnerability risk
    - **event**: intrusion risk
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCceClusterDetectRisk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCceClusterDetectRisk --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id_list": [
      {}
    ],
    "detect_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCceClusterDetectRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total clusters
  data_list.[N].images_num
    integer    Number of risky images
  data_list.[N].baseline_risk_num
    integer    Total number of baseline check risks
  data_list.[N].vul_num
    integer    Number of vulnerabilities.
  data_list.[N].event_num
    integer    Number of alarms
  data_list.[N].protect_node_num
    integer    Number of nodes with protection enabled in a cluster
  data_list.[N].node_total_num
    integer    Total number of nodes in a cluster.
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].charging_mode
    string    Billing modes.
    - **on_demand**: pay-per-use
    - **free**: free of charge
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "baseline_risk_num": 1015,
      "charging_mode": "free",
      "cluster_id": "bXXb-d21a-499a-9006-6240XXXX4402",
      "event_num": 1000,
      "images_num": 10,
      "node_total_num": 50,
      "protect_node_num": 25,
      "vul_num": 15
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
