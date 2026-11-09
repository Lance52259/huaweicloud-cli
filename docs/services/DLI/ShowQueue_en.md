# ShowQueue

This API is used to list details of a specific queue in a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/queues/{{queue_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of a queue to be queried.
```

## Examples

```bash
hcloud DLI ShowQueue --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  chargingMode
    integer    Billing mode of a queue. Value 1 indicates that queues are billed based on the used CUH. Value 2 indicates that queues are billed based on yearly/monthly packages.
  create_time
    integer    Time when the queue is created. The timestamp is expressed in milliseconds.
  cu_scale_in_limit
    integer    Lower limit of the CU value for elastic scaling of the current queue.
  cu_scale_out_limit
    integer    Upper limit of the CU value for elastic scaling of the current queue.
  cu_spec
    integer    Specifications of a queue. For a queue whose billing mode is yearly/monthly, this parameter indicates the CU value of the yearly/monthly part. For a pay-per-use queue, this parameter indicates the initial value when a user purchases a queue.
  cuCount
    integer    Minimum number of CUs that are bound to a queue. Currently, the value can only be 16, 64, or 256.
  default_flink_jar_version
    string    The default Flink JAR version of the queue.
  default_flink_sql_version
    string    The default Flink SQL version of the queue.
  default_hetu_engine_version
    string    The default HetuEngine version of the queue.
  default_spark_version
    string    The default Spark version of the queue.
  description
    string    Queue description.
  elastic_resource_pool_name
    string    Name of a new elastic resource pool. The name can contain only digits, lowercase letters, and underscores (_), but cannot contain only digits or start with an underscore (_). Length range: 1 to 128 characters.
  enterprise_project_id
    string    Specifies the enterprise project ID. 0 indicates the default enterprise project. 
     Note: 
     Users who have enabled the Enterprise Management service can set this parameter to bind a specified project.
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  owner
    string    User who creates a queue.
  queue_id
    integer    Queue id.
  queueName
    string    Queue name. The queue name is case-insensitive. The uppercase letters will be automatically converted to lowercase letters.
  queueType
    string    Queue type. The value can be sql, general, or all. If this parameter is not specified, the default value sql is used.
  resource_id
    string    Resource ID of a queue.
  resource_mode
    integer    Queue type. 
     0: shared queue 
     1: dedicated queue
  resource_type
    string    Resource type. 
     Value vm indicates a ECF cluster. 
     Value container indicates a container cluster (Kubernetes).
  support_flink_jar_versions.[N]
    array<string>    Flink JAR version supported by the queue.
  support_flink_sql_versions.[N]
    array<string>    Flink SQL version supported by the queue.
  support_hetu_engine_versions.[N]
    array<string>    HetuEngine version supported by the queue.
  support_spark_versions.[N]
    array<string>    Spark version supported by the queue.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charging_mode": 1,
  "create_time": 1559529407904,
  "cu_count": 16,
  "cu_scale_in_limit": "",
  "cu_scale_out_limit": "",
  "cu_spec": 16,
  "description": "test0",
  "enterprise_project_id": "0",
  "is_success": true,
  "message": "",
  "owner": "ei_dlics_c00228924",
  "queue_name": "carbon",
  "queue_type": "sql",
  "resource_id": "3fa02d0e-8a6a-4ad8-bc22-b1053a5124e6",
  "resource_mode": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
