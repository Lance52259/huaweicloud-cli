# CountEipAvailableResources

Querying the Number of Available EIPs

- Service: EIP (EIP)
- API Version: v3
- Request: `POST /v3/{{project_id}}/eip/resources/available`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    body    Number of public pools to be queried
  --type
    optional    string    body    Common Pool Type
```

## Examples

```bash
hcloud EIP CountEipAvailableResources/v3 --cli-profile=profileName --project_id=value --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    integer    - Return Result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
