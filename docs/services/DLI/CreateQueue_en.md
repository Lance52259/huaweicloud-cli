# CreateQueue

This API is used to create a queue. The queue will be bound to specified compute resources.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cu_count
    required    integer    body    Actual number of CUs in a queue.
  --queue_name
    required    string    body    Name of a newly created resource queue. The name can contain only digits, letters, and underscores (_), but cannot contain only digits or start with an underscore (_). Length range: 1 to 128 characters. The queue name is case-insensitive. The uppercase letters will be automatically converted to lowercase letters.
  --charging_mode
    optional    integer    body    Billing mode of a queue. This value can only be set to 1, indicating that the billing is based on the CUH used.
  --description
    optional    string    body    Description of a queue.
  --elastic_resource_pool_name
    optional    string    body    Name of a new elastic resource pool. The name can contain only digits, lowercase letters, and underscores (_), but cannot contain only digits or start with an underscore (_). Length range: 1 to 128 characters.
  --engine
    optional    string    body    Only configurable under the condition that queue_date is SQL, default is Spark. You can choose Spark engine or HetuEngin.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. The value 0 indicates the default enterprise project.  Note:  Users who have enabled the Enterprise Management service can set this parameter to bind a specified project.
  --feature
    optional    string    body    Queue feature. The options are as follows: basic: basic queue. ai: AI-enhanced queues (can be selected for SQL x86_64 dedicated queues). The default value is basic.
  --labels.[N]
    optional    array<object>    body    Tag information of the queue to be created. Currently, the tag information includes whether the queue is cross-AZ (JSON string). The value can only be 2, that is, a dual-AZ queue whose compute resources are distributed in two AZs is created.
  --platform
    optional    string    body    CPU architecture of queue compute resources.
  --properties.computeEngine.spark.nativeEnabled
    optional    string    body    Whether DLI Native is used. Currently, this involves enabling two operators: Scan and Filter.  Modifying this property for an existing queue requires restarting the queue for the changes to take effect.
  --queue_type
    optional    string    body    Queue type. The options are as follows: 
    sql
    general
    If this parameter is not specified, the default value sql is used.
  --resource_mode
    optional    integer    body    Queue resource mode. The options are as follows: 0: shared resource mode. 1: dedicated resource mode.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateQueue --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": 1,
    "cu_count": 16,
    "description": "test",
    "elastic_resource_pool_name": "string",
    "engine": "string",
    "enterprise_project_id": "string",
    "feature": "string",
    "labels": [
      {}
    ],
    "platform": "string",
    "properties": {
      "computeEngine": {
        "spark": {
          "nativeEnabled": "true"
        }
      }
    },
    "queue_name": "queue1",
    "queue_type": "sql",
    "resource_mode": 0,
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  queue_name
    string    Name of the created queue.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "is_success": true,
  "message": "message",
  "queue_name": "queue1"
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
