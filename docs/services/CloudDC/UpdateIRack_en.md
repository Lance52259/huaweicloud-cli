# UpdateIRack

This APi is used to update the iRack information.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/iracks/{{irack_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --irack_id
    required    string    path    **Definition**:
    Rack ID.
    **Constraints**:
    N/A
    **Value range**:
    Rack ID.
    **Default value**:
    N/A
  --description
    optional    string    body    **Definition**:
    Rack description.
    **Constraints**:
    N/A
    **Value range**:
    The value can contain no more than 512 characters.
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CloudDC UpdateIRack --cli-profile=profileName --project_id=value --irack_id=value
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
"update iRack successfully"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
