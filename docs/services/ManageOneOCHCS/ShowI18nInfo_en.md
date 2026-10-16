# ShowI18nInfo

This API is used to query internationalization information.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/{x-language}"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/ns-i18n`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowI18nInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "SYS.ECS": "XXX",
  "SYS.ECS.cpu_usage": "XXX",
  "SYS.ECS.cpu_usage.description": "Specifies the CPU usage in idle state of the monitored object.",
  "SYS.ECS.cpu_usage.priority": 2,
  "SYS.ECS.cpu_usage.unit": "%",
  "SYS.ECS.instance_id": "XXX",
  "SYS.ECS.instance_id.active": "XX",
  "SYS.ECS.instance_id.active.class": "active",
  "SYS.ECS.shortServiceName": "ECS"
}
```

## Common Error Codes

No built-in error code data for this service.
