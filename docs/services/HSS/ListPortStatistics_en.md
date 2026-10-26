# ListPortStatistics

This API is used to query the list of open ports. The number of servers can be queried by port or protocol type.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/port/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --port
    optional    integer    query    **Definition**
    Port number, which is used for exact match.
    **Constraints**
    When this parameter and **port_string** are used together, an exact match search is performed if one of them contains the other. If neither of them contains the other, no results will be returned.
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
    **Default Value**
    N/A
  --port_string
    optional    string    query    **Definition**
    Port string, which is used for fuzzy match.
    **Constraints**
    When this parameter and **port** are used together, an exact match search is performed if one of them contains the other. If neither of them contains the other, no results will be returned.
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    **Constraints**
    N/A
    **Range**
    - **asc**: ascending
      - **desc**: descending
    
    **Default Value**
    Sort in ascending order.
  --sort_key
    optional    string    query    **Definition**
    Sort key. Currently, sorting by port number is supported.
    **Constraints**
    N/A
    **Range**
    - **port**: port number
    
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Port Status
    **Constraints**
    N/A
    **Range**
    - **danger**: dangerous port
    - **normal**: normal port
    - **unknown**: port without known risks
    
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Port type.
    **Constraints**
    N/A
    **Range**
    - UDP
    - UDP6
    - TCP
    - TCP6
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPortStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPortStatistics --skeleton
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
    "limit": 1,
    "offset": 1,
    "port": 1,
    "port_string": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPortStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Number of open ports.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].port
    integer    **Definition**
    Port number.
    **Range**
    The value ranges from 0 to 65,535.
  data_list.[N].type
    string    **Definition**
    Port type.
    **Range**
    - UDP
    - UDP6
    - TCP
    - TCP6
  data_list.[N].num
    integer    **Definition**
    Number of ports.
    **Range**
    The value ranges from 0 to 65,535.
  data_list.[N].status
    string    **Definition**
    Risk type.
    **Range**
    - **danger**: dangerous port
    - **normal**: normal port
    - **unknown**: port without known risks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "num": 4,
      "port": 123,
      "status": "danger",
      "type": "UDP"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
