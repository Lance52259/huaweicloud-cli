# ListWebFrameworkHostInfo

This API is used to query the list of servers with a specified web framework.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/host/web-framework`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --file_name
    optional    string    query    **Definition**
    File name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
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

Run `hcloud HSS ListWebFrameworkHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebFrameworkHostInfo --skeleton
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
hcloud HSS ListWebFrameworkHostInfo --cli-profile=profileName --cli-jsonInput=request.json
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
    Server IP Address
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].name
    string    **Definition**
    Web framework name.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].version
    string    **Definition**
    Web framework version.
    **Range**
    Length: 1 to 512 characters
  data_list.[N].path
    string    **Definition**
    Web framework file path.
    **Range**
    Length: 1 to 512 characters
  data_list.[N].record_time
    integer    **Definition**
    Web framework scan time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].catalogue
    string    **Definition**
    Software type.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].file_name
    string    **Definition**
    Web framework file name.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].file_type
    string    **Definition**
    Web framework file type.
    **Range**
    Length: 1 to 32 characters
  data_list.[N].gid
    integer    **Definition**
    GID of the web framework process
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].hash
    string    **Definition**
    Web framework file hash.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].is_embedded
    integer    **Definition**
    Whether the file is compressed
    **Range**
    - 0: not compressed
    - 1: compressed file
  data_list.[N].mode
    string    **Definition**
    Web framework file permission.
    **Range**
    Length: 1 to 32 characters
  data_list.[N].pid
    integer    **Definition**
    PID of the web framework process
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].proc_path
    string    **Definition**
    Path of the web framework process.
    **Range**
    Length: 1 to 1024 characters
  data_list.[N].uid
    integer    **Definition**
    UID of the web framework process.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    Length: 1 to 128 characters
  data_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    Length: 1 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "9c2fbac4da71cd3398505bab80659db4ba1d203941d3da25cdfb3677376cd096",
      "catalogue": "web-framework",
      "container_id": "id",
      "container_name": "test",
      "file_name": "fastjson-1.2.83.jar",
      "file_type": "jar",
      "gid": 1,
      "hash": "641a4d65ab32fbfdccd9c718e3f83ebc4caabdb5e4fe5b3d51527c5fe692631d",
      "host_id": "c86852db-67e1-3684-89ce-e44da0de1398",
      "host_ip": "10.112.30.130",
      "host_name": "DESKTOP-IR68FI4",
      "is_embedded": 0,
      "mode": "-rw-r--r--",
      "name": "fastjson",
      "path": "C:\\Users\\w30074977\\AppData\\Roaming\\JetBrains\\IntelliJIdea2024.1\\plugins\\HWPluginStore\\lib\\fastjson-1.2.83.jar",
      "pid": 25320,
      "proc_path": "D:\\IntelliJ IDEA 2024.1.4\\bin\\idea64.exe",
      "record_time": 1743523314802,
      "uid": 1,
      "version": "1.2.83"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
