# ShowUsingSubnets

Queries IDs of subnets in use based on the subnet ID list and returns the subnet ID list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/subnets/using-subnets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet_ids
    optional    string    query    Subnet IDs are separated by commas (,).
```

## Examples

```bash
hcloud Workspace ShowUsingSubnets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subnet_ids.[N]
    array<string>    IDs of desktop subnets in use.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnet_ids": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
