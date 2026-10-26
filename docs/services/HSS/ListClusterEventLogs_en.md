# ListClusterEventLogs

This API is used to query the Kubernetes cluster event list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/cluster/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    query    Cluster ID
  --end_time
    required    integer    query    Maximum time for querying logs
  --limit
    required    integer    query    Number of records displayed on each page. The default value is **10**.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --start_time
    required    integer    query    Minimum time for querying logs
  --cluster_name
    optional    string    query    Cluster name
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --event_name
    optional    string    query    Event name
  --event_type
    optional    string    query    Event type. The options are as follows:
    - **Warning**
    - **Normal**
  --line_num
    optional    string    query    Page number that needs to be transferred when the CCE cluster event is queried.
  --namespace
    optional    string    query    Namespace for which the event is generated.
  --reason
    optional    string    query    Cause of the event
  --resource_name
    optional    string    query    Name of the resource where the event occurred.
  --resource_type
    optional    string    query    Indicates the type of the resource for which the event is generated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterEventLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterEventLogs --skeleton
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
    "end_time": 1,
    "enterprise_project_id": "value",
    "event_name": "value",
    "event_type": "value",
    "limit": 1,
    "line_num": "value",
    "namespace": "value",
    "offset": 1,
    "reason": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterEventLogs --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Namespace of the triggered event.
  data_list.[N].event_name
    string    Event name
  data_list.[N].event_type
    string    Event type.
  data_list.[N].resource_type
    string    Resource type
  data_list.[N].resource_name
    string    Resource name.
  data_list.[N].reason
    string    Cause of the event
  data_list.[N].line_num
    string    Row number of the CCE cluster event.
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
      "event_name": "kube-flannel-ds-5qrl6.182493b545b889d7",
      "event_type": "Normal",
      "line_num": "12345",
      "namespace": "kube-flannel",
      "reason": "Pulling image \"ghcr.io/flannel-io/flannel-cni-plugin:v1.6.2-flannel1\"",
      "resource_name": "kube-flannel-ds-5qrl6",
      "resource_type": "imagetag",
      "time": 1814080859608
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
