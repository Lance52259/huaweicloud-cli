# ShowHotInformation

This API returns the title, update time, and information level.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/overview/hot/information`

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
hcloud HSS ShowHotInformation --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.title
    string    **Definition**
    Title
    **Range**
    Length: 0 to 256 characters
  data_list.update_time
    integer    **Definition**
    Updated
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  data_list.severity_level
    string    **Definition**
    Level
    **Range**
    Length: 0 to 32 characters
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": {
    "severity_level": "Critical",
    "title": "Microsoft Releases July 2025 Security Updates",
    "update_time": 1751990400000
  },
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
