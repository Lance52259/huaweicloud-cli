# ListHostRaspProtectHistoryInfo

This API is used to query dynamic WTP events.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/rasp/protect-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --end_time
    required    integer    query    **Definition**
    End time of the query, in milliseconds. The end time cannot be earlier than the start time. The difference between the end time and start time cannot exceed 30 days. If it exceeds 30 days, the end time is set to one day later than the start time.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 4,070,880,000,000.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2000000
    **Default Value**
    0
  --start_time
    required    integer    query    **Definition**
    Start time of the query, in milliseconds. The start time cannot be earlier than 30 days ago. If an earlier time is specified, the query range is still the past 30 days.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 4,070,880,000,000.
    **Default Value**
    N/A
  --alarm_level
    optional    integer    query    **Definition**
    Alarm severity.
    **Constraints**
    N/A
    **Range**
    - **1**: critical
    - **2**: major
    - **3**: minor
    - **4**: warning
    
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHostRaspProtectHistoryInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostRaspProtectHistoryInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_level": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostRaspProtectHistoryInfo --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_ip
    string    **Definition**
    Server IP address
    **Range**
    Length: 0 to 64 characters
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].alarm_time
    integer    **Definition**
    Alarm time, in milliseconds.
    **Range**
    Minimum value: 0; maximum value: 4070880000000
  data_list.[N].threat_type
    string    **Definition**
    Threat type
    **Range**
    Length: 0 to 128 characters
  data_list.[N].alarm_level
    integer    **Definition**
    Alarm severity.
    **Range**
    - **1**: critical
    - **2**: major
    - **3**: minor
    - **4**: warning
  data_list.[N].source_ip
    string    **Definition**
    Attack source IP address.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].attacked_url
    string    **Definition**
    Attack source URL.
    **Range**
    Length: 0 to 2000 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "alarm_level": 2,
      "alarm_time": 1668394634000,
      "attacked_url": "/vulns/001-dir-1.jsp",
      "host_ip": "192.168.5.98",
      "host_name": "hss-test",
      "source_ip": "10.100.30.200",
      "threat_type": "Path Traversal"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
