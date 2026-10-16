# ListDomainProjects

This API is used to query the project list based on a specified tenant name.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/domain/{{domain_name}}/projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    path    Tenant name
```

## Examples

```bash
hcloud CBR ListDomainProjects --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  projects.[N].project_id
    string    -
  projects.[N].project_name
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
      "project_name": "cn-north-7"
    },
    {
      "project_id": "bccd81411c254e6890fe88d2f2ce406b",
      "project_name": "cn-north-7-virtual"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
