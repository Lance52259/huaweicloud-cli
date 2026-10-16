# ListVDCSOfApplication

Query application VDC list

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v5.0/applications/user/vdcs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page_no
    optional    string    query    Indicates the start position for pagination query, the value ranges from 1 to 1000.
  --page_size
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100.
```

## Examples

```bash
hcloud ManageOneSCHCS ListVDCSOfApplication --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "vdcs": [
    {
      "id": "9018fee7-bdb0-488f-8572-281bad5abfeb",
      "name": "xxxxxx"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
