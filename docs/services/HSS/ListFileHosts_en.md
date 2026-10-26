# ListFileHosts

This API is used to check the modified server list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/files/change-host`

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
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListFileHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListFileHosts --skeleton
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
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListFileHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Number of modified cloud servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].change_total_num
    integer    **Definition**
    Total number of file changes and registry changes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].change_file_num
    integer    **Definition**
    Total number of changed files.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].change_registry_num
    integer    **Definition**
    Total number of registry changes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].latest_time
    integer    **Definition**
    The time of the last file/registry change.
    **Range**
    Non-negative long integer. The time format is a 13-digit timestamp (UTC time, starting from 1970-01-01 00:00:00), in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "change_file_num": 2147483647,
      "change_registry_num": 2147483647,
      "change_total_num": 2147483647,
      "host_id": "string",
      "host_name": "string",
      "latest_time": 1609430400000
    }
  ],
  "total_num": 2147483647
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
