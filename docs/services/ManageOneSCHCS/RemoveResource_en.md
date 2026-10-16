# RemoveResource

Remove resources from an application.(supporting ecs,bms)(Deprecated. Use a new interface:/application/v3.1/applications/{application_id}/remove-resources)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/{{application_id}}/remove-resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --resources.[N].id
    required    string    body    Indicates the resource instance ID.
```

## Examples

```bash
hcloud ManageOneSCHCS RemoveResource --cli-profile=profileName --application_id=value --resources.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## Common Error Codes

No built-in error code data for this service.
