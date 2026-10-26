# ListModifyHistory

This API is used to view parameter change history.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{configuration_id}}/modify-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    Parameter template ID.
    
    To obtain the value, see [Querying Details of a DB Instance] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfo.html).
    
    After the request is processed, this parameter value is the value of **configuration_id** in the response body.
  --limit
    optional    integer    query    Number of records returned by a query. The default value is **100**. The value must be a positive integer ranging from **1** to **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListModifyHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListModifyHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  histories.[N].parameter_name
    string    Parameter name.
  histories.[N].old_value
    string    Old parameter value.
  histories.[N].new_value
    string    New parameter value.
  histories.[N].update_result
    string    Update results.
  histories.[N].is_applied
    boolean    Whether the modified template is applied.
    - **true**: yes
    - **false**: no
  histories.[N].updated
    string    Update time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  histories.[N].applied
    string    Time when the template was applied. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied": "2023-07-10T02:14:28+0000",
      "is_applied": true,
      "new_value": true,
      "old_value": false,
      "parameter_name": "binlog_rows_query_log_events",
      "update_result": "SUCCESS",
      "updated": "2023-07-10T02:14:28+0000"
    },
    {
      "applied": "2023-07-10T02:14:28+0000",
      "is_applied": true,
      "new_value": "aes-128-cfb1",
      "old_value": "aes-256-cbc",
      "parameter_name": "block_encryption_mode",
      "update_result": "SUCCESS",
      "updated": "2023-07-10T02:14:28+0000"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
