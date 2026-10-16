# CreateAgency

Automatically create an agency and assign necessary permissions when the CSS pre-configured agency does not exist.
When the CSS pre-configured agency exists, remove high-risk permissions and set to minimum permissions.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/agency/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    body    Account ID
  --domain_name
    required    string    body    Account Name
  --type
    required    string    body    Type of the created agency
```

## Examples

```bash
hcloud CSS CreateAgency/v1 --cli-profile=profileName --project_id=value --domain_id=value --domain_name=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
