# ShowDomain

This is an internal API called by the console. It is used to obtain the domain name of the source project ID only when querying a shared backup.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/domain/{{source_project_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --source_project_id
    required    string    path    Source project ID
```

## Examples

```bash
hcloud CBR ShowDomain --cli-profile=profileName --source_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_name
    string    -
  project_id
    string    -
  domain_id
    string    -
  domain_name
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "domain_id",
  "domain_name": "domain_name",
  "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
  "project_name": "cn-north-7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
