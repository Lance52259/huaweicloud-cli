# ListConfigFeatures

This API is used to obtain the feature switch list.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/config/features`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RocketMQ ListConfigFeatures --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    **Constraints**
    N/A
    **Range**
    - **true**: feature enabled
    - **false**: feature disabled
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
      "description": "rocketmq cross vpc switch",
      "featureId": "rocketmq_cross_vpc",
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
