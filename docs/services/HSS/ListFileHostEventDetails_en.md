# ListFileHostEventDetails

This API is used to check modified file information on a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/{{host_id}}/files/change-files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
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
  --status
    optional    string    query    Status. The options are as follows:
      - **all**
      - **trust**
      - **untrust**
      - **unknown**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListFileHostEventDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListFileHostEventDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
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
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListFileHostEventDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of files
  change_total_num
    integer    Total changes
  change_file_num
    integer    New files
  change_registry_num
    integer    Number of changed registries
  host_name
    string    Server name
  data_list.[N].id
    integer    id
  data_list.[N].file_name
    string    File name
  data_list.[N].file_path
    string    Directory
  data_list.[N].status
    string    File trust status
  data_list.[N].change_type
    string    Change Type
  data_list.[N].change_category
    string    Change category
  data_list.[N].after_change
    string    modified hash
  data_list.[N].before_change
    string    hash
  data_list.[N].latest_time
    integer    Last New
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "change_file_num": 1,
  "change_registry_num": 0,
  "change_total_num": 1,
  "data_list": [
    {
      "after_change": "52e747bc57b35af3433d39bc1b94b94bb5799e6308add37ab76a067c164f7899",
      "before_change": "633f033d3a79bf19fcdb22e2928719ec88dcce3f0352acb1a141a9b68d65c444",
      "change_category": "modify",
      "change_type": "file",
      "file_name": "ls",
      "file_path": "/usr/bin/ls",
      "id": 1047308,
      "latest_time": 1753097419159,
      "status": "trust"
    }
  ],
  "host_name": "test-50050369",
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
