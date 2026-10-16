# ListOperations

This API is used to list all operations on a cloud service.

- Service: CTS (CTS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/operations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    optional    string    query    Type of the resource on which operations are performed. If this parameter is used, service_type is mandatory.
  --service_type
    optional    string    query    Type of the cloud service on which operations are performed.
```

## Examples

```bash
hcloud CTS ListOperations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operations.[N].service_type
    string    Type of the cloud service on which operations are performed.
  operations.[N].resource_type
    string    Type of the resource on which operations are performed.
  operations.[N].operation_list.[N]
    array<string>    Array of operation names.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operations": [
    {
      "operation_list": [
        "updateTracker",
        "createTracker",
        "deleteTracker"
      ],
      "resource_type": "tracker",
      "service_type": "cts"
    },
    {
      "operation_list": [
        "updateNotification",
        "createNotification",
        "deleteNotification"
      ],
      "resource_type": "notification",
      "service_type": "cts"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
