# ShowMultiCloudClusterAuth

This API is used to obtain account permissions for a multi-cloud cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters/{{cluster_id}}/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowMultiCloudClusterAuth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowMultiCloudClusterAuth --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowMultiCloudClusterAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of accounts
    **Range**
    0-100
  data_list.[N].api_groups
    string    **Definition**
    API group
    **Range**
    Length: 1 to 64 characters
  data_list.[N].resources
    string    **Definition**
    Resource
    **Range**
    Length: 1 to 16 characters
  data_list.[N].function
    string    **Definition**
    Feature
    **Range**
    Length: 1 to 16 characters
  data_list.[N].is_authed
    boolean    Whether the access permission is acquired
  data_list.[N].advice
    string    **Definition**
    Suggestion
    **Range**
    Length: 1 to 128 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "advice": "For details about how to configure RBAC permissions, see section \"Configuring the kubeconfig File\" in the documentation.",
      "api_groups": "group1",
      "function": "Asset Management",
      "is_authed": false,
      "resources": "namespaces"
    },
    {
      "advice": "For details about how to configure RBAC permissions, see section \"Configuring the kubeconfig File\" in the documentation.",
      "api_groups": "group2",
      "function": "Container Security Response",
      "is_authed": false,
      "resources": "pods/status"
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
