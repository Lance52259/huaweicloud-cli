# ListJarPackageHostInfo

This API is used to query the server list of a specified middleware. You can query the middleware server list by its middleware name.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/midwares/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_name
    required    string    query    **Definition**
    File name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --category
    optional    string    query    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    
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
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
    Whether fuzzy match is used.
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

Run `hcloud HSS ListJarPackageHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListJarPackageHostInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "file_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListJarPackageHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Details**:
    Total number of servers containing the middleware
    **Range**
    The value contains 0 to 10,000 characters.
  data_list.[N].agent_id
    string    **Details**:
    agent_id
    **Range**
    The value contains 1 to 64 characters.
  data_list.[N].host_id
    string    **Details**:
    Host ID.
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].host_name
    string    **Details**:
    Server name
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].host_ip
    string    **Details**:
    Server IP address
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].file_name
    string    **Definition**
    File name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].name
    string    **Details**:
    Middleware package name (without the file name extension)
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].catalogue
    string    **Details**:
    Middleware package type
    **Range**
    The value contains 0 to 32 characters.
  data_list.[N].file_type
    string    **Definition**
    File type.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].version
    string    **Details**:
    Middleware package version
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].path
    string    **Details**:
    Middleware package path
    **Range**
    The value contains 0 to 512 characters.
  data_list.[N].hash
    string    **Details**:
    Middleware package hash
    **Range**
    The value contains 0 to 512 characters.
  data_list.[N].size
    integer    **Details**:
    Middleware package size
    **Range**
    The value ranges from 0 to 2147483647.
  data_list.[N].uid
    integer    **Details**:
    uid
    **Range**
    The value ranges from 0 to 2147483647.
  data_list.[N].gid
    integer    **Details**:
    gid
    **Range**
    The value ranges from 0 to 2147483647.
  data_list.[N].mode
    string    **Details**:
    File Permissions
    **Range**
    The value contains 0 to 32 characters.
  data_list.[N].pid
    integer    **Details**:
    Process ID.
    **Range**
    The value ranges from 0 to 2147483647.
  data_list.[N].proc_path
    string    **Details**:
    Path of the executable file of a process
    **Range**
    The value contains 0 to 1024 characters.
  data_list.[N].container_id
    string    **Details**:
    Container instance ID
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].container_name
    string    **Details**:
    Container Name
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].package_path
    string    **Details**:
    Package path
    **Range**
    The value contains 0 to 1024 characters.
  data_list.[N].is_embedded
    integer    **Details**:
    Nested Package
    **Range**
    - 0: not a nested package
    - 1: nested package
  data_list.[N].record_time
    integer    **Details**:
    Scanned On
    **Range**
    The value ranges from 0 to 4070880000000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "2d0fe7824005bf001220ad9d892e86f8af44a7d3608dab11165008ce439d3583",
      "catalogue": "util",
      "container_id": "",
      "container_name": "aaaa",
      "file_name": "rt.jar",
      "file_type": "jar",
      "gid": 0,
      "hash": "04bf14e3b1da55d95561ca78cb29caa909410051dbe047e91ad6f5c1dedb8d6d",
      "host_id": "103ed820-62e5-4754-b0f8-3e47b6dd49d2",
      "host_ip": "192.168.1.76",
      "host_name": "Do not delete the test.",
      "is_embedded": 0,
      "mode": "-rw-------",
      "name": "Java Runtime Environment",
      "package_path": "/CloudResetPwdUpdateAgent/depend/jre/bin/java",
      "path": "/CloudResetPwdUpdateAgent/depend/jre/lib/rt.jar",
      "pid": 1614,
      "proc_path": "/CloudResetPwdUpdateAgent/depend/jre/bin/java",
      "record_time": 1690513169986,
      "size": 128,
      "uid": 0,
      "version": "1.8.0_252"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
