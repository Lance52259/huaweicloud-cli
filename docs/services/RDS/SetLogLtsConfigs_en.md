# SetLogLtsConfigs

This API is used to add log config.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{engine}}/instances/logs/lts-configs`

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
    required    string    path    Engine type.
  --log_configs.[N].instance_id
    required    string    body    Instance ID.
  --log_configs.[N].log_type
    required    string    body    log type
  --log_configs.[N].lts_group_id
    required    string    body    lts_group_id
  --log_configs.[N].lts_stream_id
    required    string    body    lts_stream_id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetLogLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetLogLtsConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_configs": [
      {
        "instance_id": "value",
        "log_type": "value",
        "lts_group_id": "value",
        "lts_stream_id": "value"
      }
    ]
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SetLogLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
