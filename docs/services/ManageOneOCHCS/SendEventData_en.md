# SendEventData

Send host configuration information to CES.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://ip:port/V1.0/{project_id}/event-data"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/event-data`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].collect_time
    required    integer    body    Indicates the data collection duration. The value is a timestamp in ms.
  --[N].event.dimensions.[N].name
    required    string    body    Indicates the alarm dimension name. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --[N].event.dimensions.[N].value
    required    string    body    Indicates the alarm dimension description. The value can contain 0 to 256 characters. Only digits, uppercase letters, lowercase letters, underscores (_), hyphens (-), and Chinese characters are allowed.
  --[N].event.namespace
    required    string    body    Indicates the indicator namespace. The value must start with a letter, and can contain 3 to 32 characters. Only digits, uppercase letters, lowercase letters, and underscores (_) are allowed.
  --[N].event.type
    required    string    body    Indicates the event type. The value must start with a letter or a Chinese character and can contain a maximum of 64 characters. Only letters, underscores (_) and hyphens (-) are allowed. For example, instanc.
  --[N].ttl
    required    integer    body    Indicates the data validity period. The value ranges from 0 to 604800s (a week). If the storage duration of data exceeds the validity period, the data is automatically deleted.
  --[N].value
    required    string    body    Indicates the host configuration information. The value is a character string that can contain a maximum of 4,000 characters.
```

## Examples

1. Run `hcloud ManageOneOCHCS SendEventData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS SendEventData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "collect_time": 1,
    "event": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "namespace": "value",
      "type": "value"
    },
    "ttl": 1,
    "value": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS SendEventData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
