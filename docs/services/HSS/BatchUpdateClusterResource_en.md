# BatchUpdateClusterResource

This API is used to batch configure cluster resources.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/clusters/daemonsets/batch-config`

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
  --cpu_limit
    required    string    body    **Definition**
    Maximum number of CPUs
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
  --mem_limit
    required    string    body    **Definition**
    Maximum memory size
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
  --mode
    required    string    body    **Definition**
    Resource limit type: **default**,** customized**, or **adaptive**
    **Constraints**
    N/A
    **Range**
    - **default**: default type
    - **customized**: user-defined type
    - **adaptive**: adaptive type
    
    **Default Value**
    N/A
  --operate_all
    required    boolean    body    **Definition**
    Whether to process all clusters. If this parameter is set to **false**, **cluster_ids** has a value.
    **Constraints**
    Mandatory.
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --cluster_ids.[N]
    optional    array<string>    body    **Definition**
    ID list of clusters to be modified in batches. If the value of **operate_all** is **false**, this parameter is mandatory. If the value of **operate_all** is **true**, the **cluster_ids** parameter is not processed.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 200.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchUpdateClusterResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchUpdateClusterResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_ids": [
      {}
    ],
    "cpu_limit": "value",
    "mem_limit": "value",
    "mode": "value",
    "operate_all": true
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
hcloud HSS BatchUpdateClusterResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
