# ListK8sStatefulSets

This API is used to query the basic statefulset information list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/statefulsets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --cluster_name
    optional    string    query    Cluster name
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
  --namespace_name
    optional    string    query    Namespace
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --statefulset_name
    optional    string    query    StatefulSet name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListK8sStatefulSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListK8sStatefulSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1,
    "statefulset_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListK8sStatefulSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total StatefulSets
  last_update_time
    integer    Updated
  statefulset_info_list.[N].name
    string    StatefulSet Name
  statefulset_info_list.[N].namespace_name
    string    Name
  statefulset_info_list.[N].cluster_name
    string    Cluster.
  statefulset_info_list.[N].status
    string    Status. It can be:
    - Running: The system is running properly.
    - Failed: An exception occurs.
  statefulset_info_list.[N].protect_status
    string    Protection status. It can be:
      - closed
      - opened
  statefulset_info_list.[N].pods_num
    integer    Number of Instances
  statefulset_info_list.[N].image_name
    string    Image Name
  statefulset_info_list.[N].match_labels.[N].key
    string    Tag name
  statefulset_info_list.[N].match_labels.[N].val
    string    The tag value.
  statefulset_info_list.[N].create_time
    integer    Created At
  statefulset_info_list.[N].agent_installed_num
    integer    Number of installed agent instances in the workload
  statefulset_info_list.[N].agent_install_failed_num
    integer    Number of failed workload instances installed in a workload
  statefulset_info_list.[N].agent_not_install_num
    integer    Number of workloads without agent instances installed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "last_update_time": 1720695843000,
  "statefulset_info_list": [
    {
      "agent_install_failed_num": 1,
      "agent_installed_num": 1,
      "agent_not_install_num": 1,
      "cluster_name": "glz-2480",
      "create_time": 1720695843000,
      "image_name": "prometheus-lightweight:3.11.0",
      "match_labels": [
        {
          "key": "app.kubernetes.io/managed-by",
          "val": "prometheus-operator"
        }
      ],
      "name": "prometheus-lightweight",
      "namespace_name": "monitoring",
      "pods_num": 0,
      "protect_status": "opened",
      "status": "Running"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
