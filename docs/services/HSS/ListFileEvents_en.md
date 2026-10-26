# ListFileEvents

This API is used to modify the file list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/files/change-files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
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
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --begin_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    The value must be earlier than or equal to **end_time**. If **end_time** is not specified, the current time is used as the query time by default.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
    **Default Value**
    N/A
  --change_category
    optional    string    query    Change type. The options are as follows:
      - **all**
      - **modify**
      - **add**
      - **delete**
  --change_type
    optional    string    query    Change type. The options are as follows:
      - **all**
      - **registry**
      - **file**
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
  --file_name
    optional    string    query    File name.
  --file_path
    optional    string    query    File path.
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --status
    optional    string    query    Status. The options are as follows:
      - **all**
      - **trust**
      - **untrust**
      - **unknown**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListFileEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListFileEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "change_category": "value",
    "change_type": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "file_name": "value",
    "file_path": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListFileEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    New files
  data_list.[N].id
    integer    id
  data_list.[N].file_name
    string    File name
  data_list.[N].file_path
    string    File path
  data_list.[N].status
    string    status
  data_list.[N].host_name
    string    Server name
  data_list.[N].change_type
    string    Change type
  data_list.[N].change_category
    string    Change category
  data_list.[N].after_change
    string    modified hash
  data_list.[N].before_change
    string    hash
  data_list.[N].latest_time
    integer    Last modified
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "after_change": "string",
      "before_change": "string",
      "change_category": "all",
      "change_type": "all",
      "file_name": "string",
      "file_path": "string",
      "host_name": "string",
      "id": 2147483647,
      "latest_time": 1609430400000,
      "status": "all"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
