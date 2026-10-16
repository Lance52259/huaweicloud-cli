# ShowAppHistory

Query application busyness.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/app-history`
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
  --time
    required    string    query    Indicates the time. Valid values are last1h,last1d,last7d,last1M
```

## Examples

```bash
hcloud ManageOneSCHCS ShowAppHistory --cli-profile=profileName --application_id=value --time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "00000000",
  "resultData": [
    {
      "id": "8DD7A8D55BE137A6974F5781617B514E",
      "layer": "virtual",
      "metricInfo": {
        "business": [
          {
            "timestamp": "1587984000000",
            "timestampStr": "2020-04-27 18:40:00",
            "value": "13.0"
          },
          {
            "timestamp": "1587984300000",
            "timestampStr": "2020-04-27 18:45:00",
            "value": "12.8"
          }
        ],
        "health": [
          {
            "timestamp": "1587984000000",
            "timestampStr": "2020-04-27 18:40:00",
            "value": null
          },
          {
            "timestamp": "1587984300000",
            "timestampStr": "2020-04-27 18:45:00",
            "value": "75.0"
          }
        ]
      },
      "name": "Deployment Demonstration"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
