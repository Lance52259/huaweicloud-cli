# ShowBigkeyAutoscanConfig

This API is used to query configurations of automatic big key analysis.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/bigkey/autoscan`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ShowBigkeyAutoscanConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  enable_auto_scan
    boolean    Whether to enable scheduled cache analysis.
  schedule_at.[N]
    array<string>    UTC time of the day that analysis is scheduled for. Example: **21:00**.
  updated_at
    string    Time when the configuration is updated. The time format is 2020-06-15T02:21:18.669Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_auto_scan": true,
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "schedule_at": [
    "21:00"
  ],
  "updated_at": "2020-06-17T02:42:40.793Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4919",
  "error_msg": "Does not support bigkey analyze."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
