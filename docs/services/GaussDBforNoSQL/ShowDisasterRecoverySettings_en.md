# ShowDisasterRecoverySettings

This API is used to query the DR switchover configurations of instances.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/disaster-recovery/settings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating an Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–50
    **Default Value**
    50. If this parameter is not transferred, the first 50 records are queried by default.
  --offset
    optional    integer    query    **Definition**
    Index offset
    If offset is set to N, the query starts from the N+1 piece of data. The default value is 0, which indicates that the query starts from the first piece of data.
    **Constraints**
    The value must be a non-negative number.
    **Range**
    Non-negative integer
    **Default Value**
    0
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowDisasterRecoverySettings --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  disaster_recovery_settings.[N].instance_id
    string    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating an Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  disaster_recovery_settings.[N].switchover_ratio
    integer    **Definition**
    Percentage of faulty nodes to be taken over
    **Range**
    50
    60
    70
    80
    90
    100
  disaster_recovery_settings.[N].sync_delay
    integer    **Definition**
    Data synchronization delay of the DR instance, in seconds. If the synchronization delay between the DR instance and the primary instance exceeds this value, no DR switchover will be triggered. By default, the delay is not checked.
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of records
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disaster_recovery_settings": [
    {
      "instance_id": "d74162b942604190b991d1c39772a66ain06",
      "switchover_ratio": 50
    },
    {
      "instance_id": "e74162b942604190b991d1c39772a66ain06",
      "switchover_ratio": 100,
      "sync_delay": 10
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
