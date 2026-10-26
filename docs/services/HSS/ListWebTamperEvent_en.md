# ListWebTamperEvent

This API is used to query the web tamper protection event list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**
    Web tamper protection type.
    **Constraints**
    N/A
    **Range**
    - **container_wtp**: container WTP
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --cluster_name
    optional    string    query    **Definition**
    Cluster name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    Affected container ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --end_event_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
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
  --file_path
    optional    string    query    **Definition**
    Path of the protected file.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_private_ip
    optional    string    query    **Definition**
    Server private IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image version
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is 0.
  --process_env
    optional    string    query    **Definition**
    Process environment, which refers to the process in a container or on a host.
    **Constraints**
    N/A
    **Range**
    - **host**: host process
    - **container**: container process
    **Default Value**
    N/A
  --process_path
    optional    string    query    **Definition**
    Process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --start_event_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --web_app_name
    optional    string    query    **Definition**
    Web Application Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebTamperEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebTamperEvent --skeleton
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
    "end_event_time": 1,
    "enterprise_project_id": "value",
    "file_path": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1,
    "process_env": "value",
    "process_path": "value",
    "start_event_time": 1,
    "type": "value",
    "web_app_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebTamperEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of web tamper protection events.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].file_path
    string    **Definition**
    Protected File
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].event_description
    string    **Definition**
    Event description.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].process_path
    string    **Definition**
    Process path.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].process_cmd
    string    **Definition**
    Process command line
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].process_pid
    integer    **Definition**
    PID of the process
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_env
    string    **Definition**
    Process environment, which refers to the process in a container or on a host.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].web_app_name
    string    **Definition**
    Web Application Name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].event_time
    integer    **Definition**
    Detection time (ms)
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].host_info.host_id
    string    **Definition**
    Host ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.host_name
    string    **Definition**
    Host Name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_info.public_ip
    string    **Definition**
    Server EIP.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.private_ip
    string    **Definition**
    Private IP address of the server.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_info.asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].host_info.os_type
    string    **Definition**
    OS Type
    **Range**
    The options are as follows:
      - **Linux**
      - **Windows**
  data_list.[N].host_info.os_name
    string    **Definition**
    System Name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_info.host_status
    string    **Definition**
    Server Status
    **Range**
    The options are as follows:
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].host_info.agent_status
    string    **Definition**
    Agent Status
    **Range**
    The options are as follows:
    - **installed**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
  data_list.[N].container_info.image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.image_version
    string    **Definition**
    Image version
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.pod_name
    string    **Definition**
    Pod name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.pod_ip
    string    **Definition**
    Pod IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_info.cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].container_info.cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "container_info": {
        "cluster_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "cluster_name": "Cluster name",
        "container_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "container_name": "Container name",
        "image_name": "Image name",
        "image_version": "2.1",
        "namespace": "test",
        "pod_ip": "127.0.0.1",
        "pod_name": "test"
      },
      "event_description": "",
      "event_time": 1760946685000,
      "file_path": "",
      "host_info": {
        "agent_status": "installed",
        "asset_value": "important",
        "host_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "host_name": "Server name",
        "host_status": "ACTIVE",
        "os_name": "",
        "os_type": "Windows",
        "private_ip": "127.0.0.1",
        "public_ip": "127.0.0.1"
      },
      "process_cmd": "",
      "process_env": "",
      "process_path": "",
      "process_pid": 12121,
      "web_app_name": ""
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
