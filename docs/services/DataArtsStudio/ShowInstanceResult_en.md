# ShowInstanceResult

This API is used to obtain the instance result.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/instances/{{instance_id}}/result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --instance_id
    required    string    path    projectId
  --limit
    optional    integer    query    Number of records on a page. The value ranges from 0 to 100.
  --offset
    optional    integer    query    Paging offset. The minimum value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowInstanceResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowInstanceResult --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowInstanceResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of instances
  resources.[N].sub_rule_id
    string    Sub-rule ID
  resources.[N].sub_instance_instance_id
    string    Sub-rule instance ID
  resources.[N].abnormal_table_status
    string    Abnormal table task status. The options are as follows: **UNSUPPORTED**: not supported; **READY**: being prepared; **RUNNING**: running; **FAILED**: failed; **SUCCESS**: succeeded.
  resources.[N].results.[N]
    array<object>    Result sets
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "resources": [
    {
      "abnormal_table_status": "UNSUPPORTED",
      "results": [
        {
          "name": "1_database.dqc_test2",
          "status": "false",
          "total": "4"
        }
      ],
      "sub_instance_instance_id": "1012386190718128129",
      "sub_rule_id": "1012386182602149888"
    },
    {
      "abnormal_table_status": "UNSUPPORTED",
      "results": [
        {
          "name": "1_database.dqc_test2",
          "status": "false",
          "total": "4"
        }
      ],
      "sub_instance_instance_id": "1012386190718128128",
      "sub_rule_id": "1012386182631510017"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
