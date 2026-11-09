# RetryTask

This API is used to re-run a task.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/common/tasks/{{task_id}}/retry`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    **Definition**
    Task ID.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 64 characters.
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
  --task_type
    required    string    body    **Definition**
    Task Type
    **Constraints**
    Mandatory
    **Range**
    - cluster_scan: cluster scan.
    
    **Default Value**
    N/A
  --cluster_scan_info.cluster_info_list.[N].cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --cluster_scan_info.cluster_info_list.[N].scan_type_list.[N]
    optional    array<string>    body    **Definition**
    Scan Item Type
    **Constraints**
    N/A
    **Range**
    - **cluster_vul**: cluster vulnerability
      - **risk_assessment**: risk assessment
      - **benchmark**: security and compliance
    
    **Default Value**
    N/A
  --cluster_scan_info.range_type
    optional    string    body    **Definition**
    Range to be rescanned.
    **Constraints**
    Mandatory
    **Range**
    - all_failed_cluster: all clusters that fail to be scanned in the task.
    - specific_cluster: specifies the cluster that fails to be scanned in a task.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS RetryTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS RetryTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_info_list": [
        {
          "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
          "scan_type_list": [
            {}
          ]
        }
      ],
      "range_type": "specific_cluster"
    },
    "task_type": "cluster_scan"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS RetryTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
