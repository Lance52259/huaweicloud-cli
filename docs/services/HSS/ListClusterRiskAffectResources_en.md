# ListClusterRiskAffectResources

This API is used to query the list of cluster resources affected by cluster risks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/cluster/risk/{{risk_id}}/affected-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --risk_id
    required    string    path    Risk ID
  --cluster_id
    optional    string    query    Cluster ID.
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
  --namespace
    optional    string    query    Namespace to which the resource belongs
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --resource_name
    optional    string    query    Resource name
  --resource_type
    optional    string    query    Resource type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterRiskAffectResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterRiskAffectResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "risk_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterRiskAffectResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of resources affected by cluster risks
  data_list.[N].resource_name
    string    Resource name.
  data_list.[N].resource_id
    string    Resource ID.
  data_list.[N].resource_type
    string    Resource type
  data_list.[N].namespace
    string    Namespace to which the resource belongs.
  data_list.[N].hit_rule
    string    Hit rule of a detected resource risk
  data_list.[N].hit_path_list.[N]
    array<string>    Paths with resource risks
  data_list.[N].first_scan_time
    integer    First scanned
  data_list.[N].last_scan_time
    integer    Last scanned
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "first_scan_time": 1745311451000,
      "hit_path_list": [
        "spec.containers[0].command[1]"
      ],
      "hit_rule": "The API server container gphtest has insecure-port flag enabled",
      "last_scan_time": 1745311451000,
      "namespace": "kube-system",
      "resource_id": "02xxxxa3-1xx7-4xx0-8xxf-fffxxxxxxx88",
      "resource_name": "kube-apiserver-ecs-gph-k8s-master",
      "resource_type": "Pod"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
