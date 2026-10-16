# UpdateLtsConfig

Associate instance logs with LTS log streams. The background automatically uploads instance logs to the associated LTS log streams.
After the association is successful, certain fees will be generated. For details, see the pricing details of LTS.
The system creates a structured configuration for the selected log stream.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lts_configs.[N].instance_id
    required    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --lts_configs.[N].log_type
    required    string    body    LTS log type, which cannot be empty. The options are as follows:
    - audit_log
  --lts_configs.[N].lts_group_id
    required    string    body    LTS log group ID. You can use the LTS API to query all log groups of an account.
  --lts_configs.[N].lts_stream_id
    required    string    body    LTS log stream ID. You can use the LTS API to query all log streams in a specified log group.
```

## Examples

1. Run `hcloud DDS UpdateLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS UpdateLtsConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "lts_configs": [
      {
        "instance_id": "value",
        "log_type": "value",
        "lts_group_id": "value",
        "lts_stream_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS UpdateLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
