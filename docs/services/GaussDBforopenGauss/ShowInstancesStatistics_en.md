# ShowInstancesStatistics

This API is used to collect instance status statistics.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/instances-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowInstancesStatistics --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of instances.
    **Range**:
    N/A
  instances_statistics.[N].status
    string    **Definition**:
    Instance status.
    **Range**:
    - normal：The instance is normal.
    - abnormal：The instance is abnormal.
    - creating：The instance is being created.
    - createfail：The instance failed to be created.
    - shutdown：The instance has been stopped.
    - deleted：The instance has been deleted.
  instances_statistics.[N].count
    integer    **Definition**:
    Number of instances.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances_statistics": [
    {
      "count": 1,
      "status": "normal"
    },
    {
      "count": 2,
      "status": "abnormal"
    },
    {
      "count": 3,
      "status": "creating"
    },
    {
      "count": 4,
      "status": "createfail"
    }
  ],
  "total_count": "10,"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
