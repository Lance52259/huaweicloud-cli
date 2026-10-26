# RemoveResource

Remove resources from an application.(supporting ecs,bms)(Deprecated. Use a new interface:/application/v3.1/applications/{application_id}/remove-resources)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/{{application_id}}/remove-resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## Common Error Codes

No built-in error code data for this service.
