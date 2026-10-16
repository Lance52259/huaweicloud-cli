# ListTimeZones

Obtains time zone configurations.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/common/timezones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --time_zone_name
    optional    string    query    Filters by time zone name.
```

## Examples

```bash
hcloud Workspace ListTimeZones --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  time_zones.[N].time_zone_desc
    string    Time zone description.
  time_zones.[N].time_zone
    string    Time zone offset.
  time_zones.[N].time_zone_name
    string    Time zone name.
  time_zones.[N].time_zone_desc_us
    string    Time zone description in English.
  time_zones.[N].time_zone_desc_cn
    string    Time zone description in Chinese.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "time_zones": [
    {
      "time_zone": "GMT+08:00",
      "time_zone_desc": "(GMT+08:00) Beijing, Chongqing, Hong Kong, Urumqi, Taipei",
      "time_zone_desc_cn": "(GMT+08:00) Beijing, Chongqing, Hong Kong, Urumqi, and Taipei",
      "time_zone_desc_us": "(GMT+08:00) Beijing, Chongqing, Hong Kong, Urumqi, Taipei",
      "time_zone_name": "Asia/Shanghai"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
