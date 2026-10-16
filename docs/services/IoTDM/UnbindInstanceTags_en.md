# UnbindInstanceTags

Deleting an instance tag.

- Service: IoTDM (IoTDM)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/unbind-tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter description**: instance ID.
    **Value**: Enter up to 36 characters, including lowercase letters (a-f), digits, and hyphens (-).
  --tags.[N].key
    required    string    body    **Parameter description**: tag key. Use letters, digits, spaces, and special characters (_.:=+-@). No space is allowed at the beginning or end.
  --tags.[N].value
    optional    string    body    **Parameter description**: tag value, which can be an empty string or null. Use letters, digits, spaces, and special characters (_.:=+-@).
```

## Examples

```bash
hcloud IoTDM UnbindInstanceTags --cli-profile=profileName --project_id=value --instance_id=value --tags.[N].key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
