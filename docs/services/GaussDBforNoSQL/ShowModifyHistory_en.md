# ShowModifyHistory

This API is used to view change history of parameters of an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configuration-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Explanation：**
    Instance ID.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  --limit
    optional    integer    query    **Explanation：**
    Maximum records to be queried
    **Constraints：**
    N/A
    **Values：**
    1 to 100。
    **Default value：**
    100: If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    **Explanation：**
    Index offset
    If offset is set to N, the query starts from the N+1 piece of data. The default value is 0, which indicates that the query starts from the first piece of data.
    **Constraints：**
    The value must be a non-negative number.
    **Values：**
    Non-negative integer
    **Default value：**
    0
  --parameter_name
    optional    string    query    **Explanation：**
    Parameter name. Fuzzy search is supported.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowModifyHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "parameter_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].applied
    boolean    **Explanation：**
    Whether it has taken effect.
    **Constraints：**
    N/A
    **Values：**
    - true: A change is applied.
    - false: A change is not applied.
    **Default value：**
    N/A
  histories.[N].applied_at
    string    **Explanation：**
    Time when a change is applied
    **Constraints：**
    N/A
    **Values：**
    Format is "yyyy-MM-ddTHH:mm:ssZ".
    **T** is the separator between calendar and hourly notation of time. **Z** indicates the time zone offset.
    **Default value：**
    N/A
  histories.[N].new_value
    string    **Explanation：**
    New parameter value
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  histories.[N].old_value
    string    **Explanation：**
    Old parameter value
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  histories.[N].parameter_name
    string    **Explanation：**
    Parameter name.
    **Constraints：**
    N/A
    **Values：**
    N/A
    **Default value：**
    N/A
  histories.[N].update_result
    string    **Explanation：**
    Update result.
    **Constraints：**
    N/A
    **Values：**
    - **SUCCESS**
    - **FAILED**
    **Default value：**
    N/A
  histories.[N].updated_at
    string    **Explanation：**
    Update time.
    **Constraints：**
    N/A
    **Values：**
    Format is "yyyy-MM-ddTHH:mm:ssZ".
    **T** is the separator between calendar and hourly notation of time. **Z** indicates the time zone offset.
    **Default value：**
    N/A
  total_count
    integer    **Explanation：**
    Total number of parameter change records
    **Constraints：**
    By default, the total number of parameter change records is returned. If a parameter name is searched, the total number of records that meet the search criteria is returned.
    **Values：**
    N/A
    **Default value：**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied": true,
      "appliedAt": "2022-09-20T11:17:04+0000",
      "new_value": "500",
      "old_value": "600",
      "parameter_name": "mongos.connPoolMaxShardedConnsPerHost",
      "update_result": "FAILED",
      "updatedAt": "2022-09-20T11:17:04+0000"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
