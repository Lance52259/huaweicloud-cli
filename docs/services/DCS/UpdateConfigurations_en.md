# UpdateConfigurations

You can modify the configuration parameters of your DCS instance to optimize DCS performance based on your requirements.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --redis_config.[N].param_id
    optional    string    body    Configuration item ID.
  --redis_config.[N].param_name
    optional    string    body    Configuration item name.
  --redis_config.[N].param_value
    optional    string    body    Value of the configuration item.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS UpdateConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "redis_config": [
      {
        "param_id": "value",
        "param_name": "value",
        "param_value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS UpdateConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
