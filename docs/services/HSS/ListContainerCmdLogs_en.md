# ListContainerCmdLogs

This API is used to query the list of commands running in a container.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/cmd-histories`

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
    optional    string    query    Cluster ID.
  --cluster_name
    optional    string    query    Cluster name
  --cmd
    optional    string    query    Running command line
  --container_id
    optional    string    query    Container ID
  --container_name
    optional    string    query    Name of the container for which a log is generated.
  --end_time
    optional    integer    query    Maximum time for querying logs
  --enterprise_project_id
    optional    string    query    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --host_id
    optional    string    query    ID of the host where the container generating the log is located
  --host_ip
    optional    string    query    IP address of the host where the container generating the log is located
  --host_name
    optional    string    query    Name of the host where the container generating the log is located
  --path
    optional    string    query    Process path corresponding to the command line
  --start_time
    optional    integer    query    Minimum time for querying logs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerCmdLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerCmdLogs --skeleton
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
    "cmd": "value",
    "container_id": "value",
    "container_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "path": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerCmdLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of logs.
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
  data_list.[N].host_id
    string    Server ID.
  data_list.[N].host_name
    string    Host name
  data_list.[N].private_ip
    string    Private IP address of the host where the container is located
  data_list.[N].public_ip
    string    Host IP address.
  data_list.[N].container_name
    string    Name of the container for which the log is generated.
  data_list.[N].container_id
    string    ID of the container for which the log is generated.
  data_list.[N].cmd
    string    Command to be executed
  data_list.[N].path
    string    Process path corresponding to the command line
  data_list.[N].process_pid
    integer    PID of the process corresponding to the command line
  data_list.[N].user_name
    string    User
  data_list.[N].group_name
    string    User group to which the user who runs the command belongs
  data_list.[N].parent_process_pid
    integer    Parent process PID
  data_list.[N].parent_path
    string    Parent process path
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "d8980c20-fd83-418a-a9c1-1abe9044ee3a",
      "cluster_name": "cluster_1323",
      "cluster_type": "cce",
      "cmd": "nsenter -t 1 -m -n -i -p -u systemctl is-enabled docker",
      "container_id": "eedf8817-f486-4c4f-a395-b8373ecc7ef4",
      "container_name": "edfry",
      "group_name": "testuser",
      "host_id": "09724867-7b91-482d-9702-daf9113f1b62",
      "host_name": "agentcompile-2",
      "parent_path": "/usr/bin/containerd-shim",
      "parent_process_pid": 542637,
      "path": "/usr/bin/ls",
      "private_ip": "172.16.0.**",
      "process_pid": 12345,
      "public_ip": "100.0.0.1",
      "time": 1736925153481,
      "user_name": "testuser"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
