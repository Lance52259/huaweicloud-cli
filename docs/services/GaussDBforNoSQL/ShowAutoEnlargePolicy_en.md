# ShowAutoEnlargePolicy

This API is used to query the autoscaling policy of storage space.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/disk-auto-expansion`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
    To obtain the value, call the API for querying instances and details.
    If no instance is available, call the API for creating an instance to create one.
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowAutoEnlargePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy.size
    integer    **Definition **
    Storage limit in GB that autoscaling can increase storage space to.
    **Constraints **
    GeminiDB Cassandra instances
    Storage upper limit ≥ Current storage + 100 GB
    The storage upper limit cannot exceed the maximum storage supported by the current specifications.
    The value cannot be specified. By default, the storage is scaled up to the maximum defined by your instance specifications.
    GeminiDB Redis instances
    Storage upper limit ≥ Current storage + 1 GB
    The storage upper limit cannot exceed the maximum storage supported by the current specifications.
    The value cannot be specified. By default, the storage is scaled up to the maximum defined by your instance specifications.
    **Range **
    N/A
    **Default Value **
    N/A
  policy.step
    integer    **Definition **
    Autoscaling step (s%).
    **Constraints **
    GeminiDB Cassandra instances
    If the autoscaling step is not a multiple of 10, round it up.
    The value after the decimal point is rounded. The minimum step is 100 GB by default.
    GeminiDB Redis instances
    The value after the decimal point is rounded. The minimum step is 1 GB by default.
    If there is insufficient balance in your account, storage space may fail to be scaled up for yearly/monthly instances.
    **Range **
    GeminiDB Cassandra instances
    The value can be 10, 15, or 20, and the default value is 10.
    After autoscaling is enabled, storage space will increase by s% automatically.
    GeminiDB Redis instances
    The value can be 10, 15, or 20, and the default value is 20.
    When the storage usage is greater than 98%: If the total storage is less than 600 GB, the storage usage after autoscaling (used storage space/total storage space) will be less than 85%. If the total storage is greater than or equal to 600 GB, the system automatically scales up the storage space by over 90 GB.
    **Default Value **
    10
  policy.threshold
    integer    **Definition **
    Threshold for triggering autoscaling.
    **Constraints **
    N/A
    **Range **
    The value of a GeminiDB Cassandra instance can be 80, 85, or 90.
    The value of a GeminiDB Redis instance can be 60, 65, 70, 75, 80, 85, or 90.
    **Default Value **
    The default threshold of a GeminiDB Cassandra instance is 90, which indicates autoscaling is enabled when the used storage exceeds 90% of total storage or the available storage is less than 10 GB.
    The default threshold of a GeminiDB Redis instance is 80, which indicates autoscaling is enabled when the used storage exceeds 80% of total storage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "size": 600,
    "step": 10,
    "threshold": 90
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
