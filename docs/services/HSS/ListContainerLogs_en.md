# ListContainerLogs

This API is used to query the container log list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The default value is **10**.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --cluster_id
    optional    string    query    Cluster ID
  --cluster_name
    optional    string    query    Cluster name
  --container_id
    optional    string    query    Container ID
  --container_name
    optional    string    query    Name of the container for which a log is generated.
  --content
    optional    string    query    Log content
  --end_time
    optional    integer    query    Maximum time for querying logs
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --host_ip
    optional    string    query    IP address of the host where the container that generates the log is located
  --line_num
    optional    string    query    Page number that needs to be transferred when the CCE cluster container logs are queried.
  --namespace
    optional    string    query    Namespace to which the container generating the log belongs.
  --pod_id
    optional    string    query    ID of the pod to which the container that generates the log belongs
  --pod_ip
    optional    string    query    IP address of the pod to which the container that generates the log belongs
  --pod_name
    optional    string    query    Name of the pod to which the container that generates the log belongs
  --start_time
    optional    integer    query    Minimum time for querying logs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerLogs --skeleton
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
    "container_id": "value",
    "container_name": "value",
    "content": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_ip": "value",
    "limit": 1,
    "line_num": "value",
    "namespace": "value",
    "offset": 1,
    "pod_id": "value",
    "pod_ip": "value",
    "pod_name": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of logs
  data_list.[N].cluster_name
    string    Cluster name
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].cluster_type
    string    Cluster type. Its value can be:
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  data_list.[N].time
    integer    Time when a log is generated
  data_list.[N].namespace
    string    Namespace to which container logs belong
  data_list.[N].pod_name
    string    Name of the pod to which the container for which the log is generated belongs
  data_list.[N].pod_id
    string    ID of the pod to which the container for which the log is generated belongs
  data_list.[N].pod_ip
    string    IP address of the pod to which the container generating the log belongs
  data_list.[N].host_ip
    string    IP address of the host where the container generating the log is located
  data_list.[N].container_name
    string    Name of the container for which the log is generated.
  data_list.[N].container_id
    string    ID of the container for which the log is generated.
  data_list.[N].content
    string    Log content
  data_list.[N].line_num
    string    Row number of a container log in the CCE cluster.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "cluster_type": "cce",
      "container_id": "16***0dc-94cb-4ca3-9087-06***cd168c1",
      "container_name": "k8s_infer-3bb780ef-01b2-45b3-bf0c-fc758d507ce1_infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_1dbafeed-e3bb-4bc6-9eaa-1f9bdb50df26_1",
      "content": "successfully started container k8s_infer-3bb780ef-01b2-45b3-bf0c-fc758d507ce1_infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_1dbafeed-e3bb-4bc6-9eaa-1f9bdb50df26_1",
      "host_ip": "192.168.0.9",
      "line_num": "123123",
      "namespace": "hss",
      "pod_id": "b075094b-d21a-499a-9006-624089c94402",
      "pod_ip": "192.168.0.93",
      "pod_name": "infer-39cce5d3-07b2-4794-a69d-fc758d507ce1-gruhs-role-0-5d5hzbq",
      "time": 1814080859608
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
