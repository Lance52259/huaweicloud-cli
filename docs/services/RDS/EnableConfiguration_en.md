# EnableConfiguration

This API is used to apply a parameter template.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}/apply`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --config_id
    required    string    path    Parameter template ID
  --instance_ids.[N]
    required    array<string>    body    DB instance ID list
```

## Examples

1. Run `hcloud RDS EnableConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS EnableConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS EnableConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_results": [
    {
      "instance_id": "fe5f5a07539c431181fc78220713aebein01",
      "instance_name": "zyy1",
      "restart_required": false,
      "success": true
    },
    {
      "instance_id": "73ea2bf70c73497f89ee0ad4ee008aa2in01",
      "instance_name": "zyy2",
      "restart_required": false,
      "success": true
    }
  ],
  "configuration_id": "cf49bbd7d2384878bc3808733c9e9d8bpr01",
  "configuration_name": "paramsGroup-bcf9",
  "success": true
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
