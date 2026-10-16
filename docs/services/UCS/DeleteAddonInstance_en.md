# DeleteAddonInstance

This API is used to uninstall an add-on instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/addons/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Add-on instance ID
  --cluster_id
    optional    string    query    If **cluster_id** is left empty, **cluster_id** of **addonInstance** is used. If **cluster_id** is not left empty, check whether **cluster_id** of **addonInstance** is the same as that in the query.
```

## Examples

```bash
hcloud UCS DeleteAddonInstance --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
