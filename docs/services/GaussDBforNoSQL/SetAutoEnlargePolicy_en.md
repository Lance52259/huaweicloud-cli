# SetAutoEnlargePolicy

This API is used to configure an automatic scale-up policy.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/disk-auto-expansion`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_ids.[N]
    required    array<string>    body    IDs of instances for which storage autoscaling is enabled
  --policy.size
    optional    integer    body    **Definition **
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
  --policy.step
    optional    integer    body    **Definition **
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
  --policy.threshold
    optional    integer    body    **Definition **
    Threshold for triggering autoscaling.
    **Constraints **
    N/A
    **Range **
    The value of a GeminiDB Cassandra instance can be 80, 85, or 90.
    The value of a GeminiDB Redis instance can be 60, 65, 70, 75, 80, 85, or 90.
    **Default Value **
    The default threshold of a GeminiDB Cassandra instance is 90, which indicates autoscaling is enabled when the used storage exceeds 90% of total storage or the available storage is less than 10 GB.
    The default threshold of a GeminiDB Redis instance is 80, which indicates autoscaling is enabled when the used storage exceeds 80% of total storage.
  --switch_option
    optional    string    body    Whether autoscaling is enabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL SetAutoEnlargePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL SetAutoEnlargePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "policy": {
      "size": 0,
      "step": 0,
      "threshold": 0
    },
    "switch_option": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL SetAutoEnlargePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_results.[N].error_message
    string    **Definition **
    Error message
    **Range **
    N/A
  error_results.[N].instance_id
    string    **Definition **
    Instance ID
    **Range **
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_results": [
    {
      "error_message": "xxxasdas",
      "instance_id": "fsafadsfin02"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
