# CheckPutEvents

This API is used to precheck whether the events from an event source can be published successfully. For example, an event can be published successfully only if there is a subscription to the event source.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/events/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sources.[N].channel_id
    optional    string    body    ID of the event channel.
  --sources.[N].source_name
    optional    string    body    Name of the event source.
```

## Examples

```bash
hcloud EG CheckPutEvents --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  failed_count
    integer    Number of events that fail the precheck.
  sources.[N].channel_id
    string    ID of the event channel.
  sources.[N].source_name
    string    Name of the event source.
  sources.[N].check_result
    boolean    Result indicating whether the event will be successfully published.
  sources.[N].check_detail
    string    Details about the precheck result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_count": 0,
  "sources": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
