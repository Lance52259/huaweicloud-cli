# ShowTransactionSwitchStatus

Querying the historical transaction switch.
Currently, only MySQL DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/transaction/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Database type. MySQL is supported.
```

## Examples

```bash
hcloud DAS ShowTransactionSwitchStatus --cli-profile=profileName --project_id=value --instance_id=value --datastore_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_status
    string    Switch status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "switch_status": "Enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
