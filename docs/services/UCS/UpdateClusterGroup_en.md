# UpdateClusterGroup

This API is used to update the description of a fleet. You must have the permission to update the fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clustergroups/{{clustergroupid}}/description`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --description
    required    string    body    Fleet description
```

## Examples

```bash
hcloud UCS UpdateClusterGroup --cli-profile=profileName --clustergroupid=value --description=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
