# ListTraceResources

This API is used to query the resources involved in the traces.

- Service: CTS (CTS)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details, see Obtaining an Account ID and Project ID.
```

## Examples

```bash
hcloud CTS ListTraceResources --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].service_type
    string    Cloud service type. The value must be the acronym of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
  resources.[N].resource.[N]
    array<string>    Resources corresponding to the cloud services.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource": [
        "trace",
        "notification",
        "tracker"
      ],
      "service_type": "CTS"
    },
    {
      "resource": [
        "xxxx1",
        "xxxx2"
      ],
      "service_type": "AOM"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
