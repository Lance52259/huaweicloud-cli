# ListLogLtsConfigs

This API is used to list log config.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/{{engine}}/instances/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --engine
    required    string    path    Engine type. Currently, only mysql is supported.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project id .
  --instance_id
    optional    string    query    Specifies the instance ID.
  --instance_name
    optional    string    query    Specifies the instance Name.
  --instance_status
    optional    string    query    instance status
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value must be a number and cannot be a negative number.
  --sort
    optional    string    query    sort
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListLogLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListLogLtsConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "instance_status": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListLogLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs
    array    LTS config of instance
  instance_lts_configs.instance
    string    instance info detail
  instance_lts_configs.instance.actions
    array    instance ongoing action
  instance_lts_configs.instance.engine_category
    string    engine category
  instance_lts_configs.instance.engine_name
    string    engine name
  instance_lts_configs.instance.engine_version
    string    engine version
  instance_lts_configs.instance.enterprise_project_id
    string    enterprise project id
  instance_lts_configs.instance.id
    string    instance id
  instance_lts_configs.instance.name
    string    instance name
  instance_lts_configs.instance.status
    string    instance status
  instance_lts_configs.lts_configs
    array    LTS config info detail
  instance_lts_configs.lts_configs.enabled
    boolean    whether log is uploaded to LTS
  instance_lts_configs.lts_configs.log_type
    string    log type
  instance_lts_configs.lts_configs.lts_group_id
    string    log group ID
  instance_lts_configs.lts_configs.lts_stream_id
    string    log stream ID
  total_count
    integer    count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "string"
        ],
        "engine_category": "string",
        "engine_name": "string",
        "engine_version": "string",
        "enterprise_project_id": "string",
        "id": "string",
        "name": "string",
        "status": "string"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "string",
          "lts_group_id": "string",
          "lts_stream_id": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
