# ListConfigFeatures

This API is used to query the feature switch list.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/config/features`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RabbitMQ ListConfigFeatures --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  features.[N].featureId
    string    **Definition**
    Feature ID.
    **Range**
    N/A
  features.[N].status
    integer    **Definition**
    Status.
    **Range**
    - **1**: enabled
    - **0**: disabled
  features.[N].description
    string    **Definition**
    Feature description.
    **Range**
    N/A
  totalRecord
    integer    **Definition**
    Total number of features.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "features": [
    {
      "description": "run log task feature switch",
      "featureId": "rabbitmq_run_log_enable",
      "status": 0
    },
    {
      "description": "pdp5 check permission enable",
      "featureId": "pdp5_auth_enable",
      "status": 1
    }
  ],
  "totalRecord": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
