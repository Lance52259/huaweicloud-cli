# ListContainers

This API is used to query the basic container information list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_container
    optional    boolean    query    **Definition**
    Whether the container is managed by a cluster.
    **Constraints**
    N/A
    **Range**
      - **true**: The container is managed by a cluster.
      - **false**: The container is not managed by the cluster.
    **Default Value**
    false
  --container_name
    optional    string    query    **Definition**
    Container name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    0
  --pod_name
    optional    string    query    **Definition**
    Pod name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_container": true,
    "container_name": "value",
    "enterprise_project_id": "value",
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "pod_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of containers.
    **Range**
    The value range is 0 to 2,147,483,647.
  last_update_time
    integer    **Definition**
    Last update time.
    **Range**
    The value range is 0 to 4,071,095,999,000.
  data_list.[N].id
    string    **Definition**
    ID
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].region_id
    string    **Definition**
    Region.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].status
    string    **Definition**
    Container status.
    **Range**
    - **Running**
    - **Terminated**
    - **Waiting**
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 4,071,095,999,000.
  data_list.[N].cpu_limit
    string    **Definition**
    CPU limit.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].memory_limit
    string    **Definition**
    Memory limit.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].restart_count
    integer    **Definition**
    Number of restarts.
    **Range**
    The value range is 0 to 20.
  data_list.[N].pod_name
    string    **Definition**
    Pod name.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].cluster_name
    string    **Definition**
    Cluster.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    - **k8s**: native Kubernetes cluster
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  data_list.[N].risky
    boolean    **Definition**
    Risky or not.
    **Range**
    **true** (risky) or **false** (safe)
  data_list.[N].low_risk
    integer    **Definition**
    Number of low risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].medium_risk
    integer    **Definition**
    Number of medium risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].high_risk
    integer    **Definition**
    Number of high risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].fatal_risk
    integer    **Definition**
    Number of critical risks.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "352f4ef1-ce57-11ee-8cb3-0255ac100b0f",
      "cluster_name": "glz-hss",
      "cluster_type": "cce",
      "container_id": "d7354abc9c18c68ab3e48e3481624125e415766b6d03eefc5770ff70c5391c8d",
      "container_name": "node-exporter",
      "cpu_limit": "500m",
      "create_time": 1708453039000,
      "fatal_risk": 0,
      "high_risk": 0,
      "id": "xxxxx",
      "image_name": "official/node-exporter:3.9.5",
      "low_risk": 0,
      "medium_risk": 0,
      "memory_limit": "1Gi",
      "pod_name": "node-exporter-l4m75",
      "region_id": "cn-north-4",
      "restart_count": 0,
      "risky": false,
      "status": "Running"
    }
  ],
  "last_update_time": 1710097200019,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
