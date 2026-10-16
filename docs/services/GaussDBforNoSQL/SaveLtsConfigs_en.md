# SaveLtsConfigs

- After instance logs are associated with LTS log flows, the background automatically uploads instance logs to the associated LTS log flows.
- After the association is successful, a fee will be charged. For details about the charging, see the pricing details of the Cloud Log Service (LTS).
- The system creates a structured configuration of the log type for the current log flow. If the structured configuration of other log types already exists for the log flow, the system overwrites the configuration.


- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_ids.[N]
    required    array<string>    body    List of instance ids to be associated.
  --log_type
    required    string    body    Log type. slow_log Indicates the slow log.
  --lts_group_id
    required    string    body    ID of the LTS log group. You can obtain the value using the cloud log service API - Query All Log Groups under an Account.
  --lts_stream_id
    required    string    body    LTS Indicates the ID of the log flow. You can obtain the value using the cloud Log service API - Querying All Log Flows in a Specified Log Group.
```

## Examples

1. Run `hcloud GaussDBforNoSQL SaveLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SaveLtsConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "log_type": "value",
    "lts_group_id": "value",
    "lts_stream_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL SaveLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
