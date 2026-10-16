# UpdateProjectDomain

Update the domain of the project.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/domains/{{domain_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Identifies a domain.
  --domain_name
    required    string    body    Domain Name
```

## Examples

```bash
hcloud ProjectMan UpdateProjectDomain --cli-profile=profileName --project_id=value --domain_id=value --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_name
    string    Domain Name
  domain_id
    string    Identifies a domain.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "string",
  "domain_name": "Domain Demo"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
