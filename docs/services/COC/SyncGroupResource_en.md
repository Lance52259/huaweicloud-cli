# SyncGroupResource

Intelligent Synchronization of Group Resources.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/groups/{{id}}/sync`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Group ID.
  --provider
    optional    string    body    Resource
  --type
    optional    string    body    Resource Type
```

## Examples

```bash
hcloud COC SyncGroupResource --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    integer    Synchronize resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\"data\":\"1e72da19-6fa7-438e-8797-da43f4d8a48a\"}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
