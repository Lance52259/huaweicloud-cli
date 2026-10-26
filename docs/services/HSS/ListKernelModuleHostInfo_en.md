# ListKernelModuleHostInfo

This API is used to query the list of servers with a specified kernel module.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/host/kernel-module`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    query    **Definition**
    Kernel module name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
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
  --host_ip
    optional    string    query    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
    **Default Value**
    N/A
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
  --part_match
    optional    boolean    query    **Definition**
    Whether fuzzy match is used. The default value is false.
    **Constraints**
    N/A
    **Range**
    - **true**: fuzzy match
    - **false**: exact match
    
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListKernelModuleHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListKernelModuleHostInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "part_match": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListKernelModuleHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10000
  data_list.[N].agent_id
    string    **Definition**
    agent id
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_id
    string    **Definition**
    Host ID.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_ip
    string    **Definition**
    Server IP address.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].kernel_module_info.name
    string    **Definition**
    Kernel module name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].kernel_module_info.file_name
    string    **Definition**
    File name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].kernel_module_info.version
    string    **Definition**
    Kernel module version
    **Range**
    Length: 0 to 64 characters
  data_list.[N].kernel_module_info.srcversion
    string    **Definition**
    Source Code Version
    **Range**
    Length: 0 to 64 characters
  data_list.[N].kernel_module_info.path
    string    **Definition**
    File path
    **Range**
    Length: 0 to 1024 characters
  data_list.[N].kernel_module_info.size
    integer    **Definition**
    File size
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].kernel_module_info.mode
    string    **Definition**
    File permissions
    **Range**
    Length: 0 to 32 characters
  data_list.[N].kernel_module_info.uid
    integer    **Definition**
    File UID
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].kernel_module_info.ctime
    integer    **Definition**
    File creation time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].kernel_module_info.mtime
    integer    **Definition**
    Last Modified At
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].kernel_module_info.hash
    string    **Definition**
    File hash.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].kernel_module_info.desc
    string    **Definition**
    Description of the kernel module
    **Range**
    Length: 0 to 256 characters
  data_list.[N].kernel_module_info.record_time
    integer    **Definition**
    Scanned On
    **Range**
    Minimum value: 0; maximum value: 2^63-1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "0468ae863af2d520b4e426c725b1c2f32ec7aefda934135e66a8e1e4a6fec6d9",
      "host_id": "44b23fe0-ac3d-4afc-a730-b4cece1602bd",
      "host_ip": "192.168.0.120",
      "host_name": "ecs-5203460302",
      "kernel_module_info": {
        "ctime": 1686050078,
        "desc": "Virtio network driver",
        "file_name": "virtio_net.ko.xz",
        "hash": "f14edaaae23e7741d923199326d67b99d536a2679f6221685697d4f8f0e2944d",
        "mode": "-rw-r--r--",
        "mtime": 1679856808,
        "name": "virtio_net",
        "path": "/lib/modules/5.10.0-60.18.0.50.r865_35.hce2.x86_64/kernel/drivers/net/virtio_net.ko.xz",
        "record_time": 1743408098179,
        "size": 35740,
        "srcversion": "59C4CA8527D365091B08EE1",
        "uid": 0,
        "version": ""
      }
    }
  ],
  "total_num": 38
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
