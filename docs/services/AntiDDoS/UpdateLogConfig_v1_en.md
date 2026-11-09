# UpdateLogConfig

Update user full log settings

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/antiddos/lts-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    enterprise project id
  --enabled
    optional    boolean    body    Whether to enable logs
  --lts_id_info.lts_attack_stream_id
    optional    string    body    -
  --lts_id_info.lts_group_id
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AntiDDoS UpdateLogConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS UpdateLogConfig/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "lts_id_info": {
      "lts_attack_stream_id": "string",
      "lts_group_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AntiDDoS UpdateLogConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
