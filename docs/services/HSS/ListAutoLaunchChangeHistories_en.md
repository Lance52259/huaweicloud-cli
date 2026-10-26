# ListAutoLaunchChangeHistories

This API is used to obtain the historical change records of auto-startup items.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/auto-launch/change-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auto_launch_name
    optional    string    query    **Definition**
    Auto-started item name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    End time, which is a 13-digit timestamp.
    **Constraints**
    The value must be greater than or equal to **begin_time**. If **begin_time** is not specified, the query starts from timestamp 0.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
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
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    Server IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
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
  --sort_dir
    optional    string    query    **Definition**
    Sorting order. The default order is descending. If **sort_key** is set to **recent_scan_time**, this parameter determines the sorting order. If **sort_key** is set to other values, data is sorted in descending order.
    **Constraints**
    N/A
    **Range**
    - **asc**: The query results are displayed in ascending order.
    - **desc**: The query results are displayed in the descending order.
    
    **Default Value**
    N/A
  --sort_key
    optional    string    query    **Definition**
    Key value used for sorting. Currently, data can only be sorted by **recent_scan_time**, and the value of **sort_dir** determines whether to sort the data in ascending or descending order.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --start_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --type
    optional    integer    query    **Definition**
    Auto-started item type.
    **Constraints**
    N/A
    **Range**
    - **0**: auto-started service
    - **1**: scheduled task
    - **2**: preloaded dynamic library
    - **3**: run registry key
    - **4**: startup folder
    
    **Default Value**
    N/A
  --variation_type
    optional    string    query    **Definition**
    Change type.
    **Constraints**
    N/A
    **Range**
      - **add**
    - **delete**
    - **modify**
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAutoLaunchChangeHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAutoLaunchChangeHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "auto_launch_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": 1,
    "type": 1,
    "variation_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAutoLaunchChangeHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].variation_type
    string    **Definition**
    Change type.
    **Range**
      - **add**
    - **delete**
    - **modify**
  data_list.[N].type
    integer    **Definition**
    Auto-started item type.
    **Range**
    - **0**: auto-started service
    - **1**: scheduled task
    - **2**: preloaded dynamic library
    - **3**: run registry key
    - **4**: startup folder
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].path
    string    **Definition**
    Path of an auto-started item.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].hash
    string    **Definition**
    Hash value of the file generated using the SHA256 algorithm.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].run_user
    string    **Definition**
    User who starts the execution.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].name
    string    **Definition**
    Auto-started item name.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].recent_scan_time
    integer    **Definition**
    Last update time. The value is a 13-bit timestamp.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "d83c7be8a106485a558f97446617443b87604c8116e3cf0453c2a44exxxxxxxx",
      "hash": "xxxxxxxx227bffa0c04425ba6c8e0024046caa38dfbca6281b40109axxxxxxxx",
      "host_id": "host_id",
      "host_ip": "host_ip",
      "host_name": "host_name",
      "name": "S12hostguard",
      "path": "/path",
      "recent_scan_time": 1668246126302,
      "run_user": "SYSTEM",
      "type": 0,
      "variation_type": "add"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
