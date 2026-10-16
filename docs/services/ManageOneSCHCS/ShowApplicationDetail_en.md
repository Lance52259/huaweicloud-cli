# ShowApplicationDetail

Query application detail.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Indicates the app id.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowApplicationDetail --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "comment": "approved",
  "creator": "B",
  "descriptions": "9e5466bsdfsdf89sdfsdf3sdfsdf7cea3e637503",
  "id": "2354353254345",
  "inCharger": "A",
  "inCharger_infos": [
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxx",
      "phone": "xx-xxxx"
    },
    {
      "description": "xxx",
      "email": "xx@example.com",
      "name": "xxx1",
      "phone": "xx-xxx"
    }
  ],
  "inchargerDescription": "xxx",
  "inchargerEmail": "xxxx@example.com",
  "inchargerPhone": "xxx",
  "name": "application_1",
  "portal": [
    {
      "description": "Management console 2",
      "name": "Cloud Environment"
    },
    {
      "description": "Management console （ABC）1",
      "name": "Local Environment"
    }
  ],
  "projectName": "project_1",
  "status": "online",
  "supporter": "C",
  "supporterDescription": "xxx",
  "supporterEmail": "xxx@example.com",
  "supporterPhone": "xxx",
  "supporter_infos": [
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxx",
      "phone": "xx-xxx"
    },
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxxx2",
      "phone": "xxx-xxxx"
    }
  ],
  "typeName": "bigDataApplication",
  "vdcName": "vdc_1",
  "version": "v3.0"
}
```

## Common Error Codes

No built-in error code data for this service.
