# ShowClickHouseLtsConfig

This API is used to query LTS configurations of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/clickhouse/instances/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --instance_id
    optional    string    query    ClickHouse instance ID, which is compliant with the UUID format.
  --instance_name
    optional    string    query    Instance name.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. The default value is **0**. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowClickHouseLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowClickHouseLtsConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowClickHouseLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    Log type.
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    LTS log group ID.
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    LTS log stream ID.
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    Whether LTS configurations are enabled.
  instance_lts_configs.[N].instance.id
    string    ClickHouse instance ID.
  instance_lts_configs.[N].instance.name
    string    Instance name.
  instance_lts_configs.[N].instance.mode
    string    Primary/standby role of an instance.
  instance_lts_configs.[N].instance.engine_name
    string    Engine type.
  instance_lts_configs.[N].instance.engine_version
    string    Engine version.
  instance_lts_configs.[N].instance.status
    string    Instance status.
  instance_lts_configs.[N].instance.enterprise_project_id
    string    Enterprise project ID.
  instance_lts_configs.[N].instance.enterprise_project_name
    string    Enterprise project name.
  total_count
    integer    Total number of instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "clickhouse",
        "engine_version": "2.0.48",
        "enterprise_project_id": "0",
        "enterprise_project_name": "string",
        "id": "4c2614fe03ae4ec28184a277b8c00c03in07",
        "mode": "Cluster",
        "name": "gauss-8c01",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": false,
          "log_type": "slow_log",
          "lts_group_id": "460d8437-9dcb-47d0-8c56-5758f2042272",
          "lts_stream_id": "bad1ca5d-e347-437f-be89-f2e08ce117b8"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
