# ListQueues

This API is used to list all queues under the project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_type
    optional    string    query    Parameter explanation: Types of queues Example: sql
    Constraints and limitations: not have
    Value range: sql, general, all
    Default value: sql
  --tags
    optional    string    query    Parameter explanation: Filter queries based on tags Example: taga=tagb, owner=ph Constraints and limitations: A string that matches 'key1=value1,key2=value2' Value range: not have Default value: not have
  --with-charge-info
    optional    boolean    query    Do you want to return the charging information Example: True
    Constraints and limitations: not have
    Value range: true, false
    Default value: not have
  --with-priv
    optional    boolean    query    Whether to return permission information Example: true
    Constraints and limitations: not have
    Value range: true, false
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListQueues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListQueues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "queue_type": "value",
    "tags": "value",
    "with-charge-info": true,
    "with-priv": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Parameter explanation: Whether the request execution was successful. 'true' indicates successful execution of the request Example: true
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  message
    string    Parameter explanation: System prompt message, when executed successfully, the message may be empty Example: test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].charging_mode
    integer    Parameter explanation: The charging mode of the queue. '1' indicates charging based on CU hours. '2' means charged on a yearly and monthly basis. Example: 16
    Constraints and limitations: not have
    Value range: 1, 2
    Default value: not have
  queues.[N].cidr_in_mgntsubnet
    string    Parameter explanation: Manage subnet segments Example: 10.23.128.0/24
    Constraints and limitations: A string that conforms to the format of the network segment
    Value range: not have
    Default value: not have
  queues.[N].cidr_in_subnet
    string    Parameter explanation: Subnet segment Example: 10.23.128.0/24
    Constraints and limitations: A string that conforms to the format of the network segment
    Value range: not have
    Default value: not have
  queues.[N].cidr_in_vpc
    string    Parameter explanation: The network segment of the queue's Virtual Private Cloud (VPC). Suggested use of network segment: 192.168.0.0/8~28172.16.0.0/12~28192.168.0/16~28 Example: 192.168.0.0/8
    Constraints and limitations: A string that conforms to the format of the network segment
    Value range: not have
    Default value: not have
  queues.[N].create_time
    integer    Parameter explanation: The time when the queue was created. It is a timestamp in milliseconds Example: 1553168198000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  queues.[N].cu_count
    integer    Parameter explanation: The number of computing units bound to the queue, which is the current number of CUs in the queue Example: 16
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  queues.[N].cu_scale_in_limit
    integer    Parameter explanation: The lower limit of CU value for the current queue's elastic expansion and contraction capacity Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  queues.[N].cu_scale_out_limit
    integer    Parameter explanation: The upper limit of CU value for the current queue's elastic expansion and contraction capacity Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  queues.[N].cu_spec
    integer    Parameter explanation: The size and specifications of the queue. For the packet cycle queue, it represents the CU value of the packet cycle part; For on-demand queues, it represents the initial value when the user purchases the queue Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  queues.[N].default_flink_jar_version
    string    Parameter explanation: Default Flink JAR version for queue Example: 1.17
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].default_flink_sql_version
    string    Parameter explanation: Default Flink SQL version for queue Example: 1.17
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].default_hetu_engine_version
    string    Parameter explanation: The default HetuEngine version for the queue Example: 2.1.0
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].default_spark_version
    string    Parameter explanation: Default Spark version for queue Example: 2.4.5
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].description
    string    Parameter explanation: Queue description information Example: des
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].elastic_resource_pool_name
    string    Parameter explanation: Elastic resource pool name Example: dli_tool_0509
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].engine
    string    Parameter explanation: Engine Example: spark
    Constraints and limitations: not have
    Value range: spark, hetuEngine
    Default value: not have
  queues.[N].enterprise_project_id
    string    Parameter explanation: Enterprise Project ID. 0 "represents default, which is the default enterprise project. Explanation: Users who have activated enterprise management services can set this parameter to bind to specified projects. Example: 0
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].feature
    string    Parameter explanation: Queue characteristics Example: basic
    Constraints and limitations: not have
    Value range: basic (Basic type) ai (AI enhanced, only SQL's x86_64 exclusive queue supports selection)
    Default value: basic
  queues.[N].is_restarting
    boolean    Parameter explanation: Is it in a reboot state. The default value is 'false' Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  queues.[N].labels
    string    Parameter explanation: The label information of the queue currently only supports setting cross az configurations, multi_az=2 Example: { \ "multi_az \": \ "2 \" }
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  queues.[N].owner
    string    Parameter explanation: Users who create queues Example: ei_dlics_c00228924
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].platform
    string    Parameter explanation: CPU architecture for queue computing resources Example: 0
    Constraints and limitations: A string that conforms to the CPU architecture format
    Value range: not have
    Default value: not have
  queues.[N].queue_id
    integer    Parameter explanation: queue id Example: 10
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].queue_name
    string    Parameter explanation: queue name Example: datasource_comnection
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].queue_resource_type
    string    Parameter explanation: The resource type to which the queue belongs Example: vm
    Constraints and limitations: not have
    Value range: vm container
    Default value: not have
  queues.[N].queue_type
    string    Parameter explanation: Types of queues Example: SQL
    Constraints and limitations: not have
    Value range: sql, general, all
    Default value: all
  queues.[N].resource_id
    string    Parameter explanation: The resource ID of the queue Example: 26afb850-d3c9-42c1-81c0-583d1163e80f
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].resource_mode
    integer    Parameter explanation: Queue type. 0:Shared queue, 1: Exclusive queue Example: 0
    Constraints and limitations: not have
    Value range: 0,1
    Default value: not have
  queues.[N].support_flink_jar_versions.[N]
    array<string>    Parameter explanation: Flink JAR versions supported by the queue Example: [ 1.17 ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].support_flink_sql_versions.[N]
    array<string>    Parameter explanation: Flink SQL versions supported by the queue Example: [ 1.17 ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].support_hetu_engine_versions.[N]
    array<string>    Parameter explanation: HetuEngine versions supported by the queue Example: [ 2.1.0 ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].support_opensource_flink_versions.[N]
    array<string>    Parameter Explanation: supported Flink Versions List Example: [1.12, 1.15]
    Constraints:  not have
    Value Range: not have
    Default Value: not have
  queues.[N].support_spark_versions.[N]
    array<string>    Parameter explanation: Spark versions supported by the queue Example: [ 2.4.5 ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queues.[N].used_cu
    number    Parameter Explanation: CU used in the queue Example: 6.0
    Constraint: not have
    Range: Greater than or equal to 0
    Default Value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "test",
  "queues": [
    {
      "charging_mode": 1,
      "cidr_in_mgntsubnet": "10.23.128.0/24",
      "cidr_in_subnet": "10.23.128.0/24",
      "cidr_in_vpc": "10.0.0.0/8",
      "create_time": 1553168198000,
      "cu_count": 16,
      "cu_scale_in_limit": 0,
      "cu_scale_out_limit": 0,
      "cu_spec": 0,
      "default_flink_jar_version": 1.17,
      "default_flink_sql_version": 1.17,
      "default_hetu_engine_version": "2.1.0",
      "default_spark_version": "2.4.5",
      "description": "des",
      "elastic_resource_pool_name": "dli_pool_0509",
      "engine": "spark",
      "enterprise_project_id": "0",
      "feature": "basic",
      "is_restarting": false,
      "labels": {
        "\\\"multi_az\\\":\\\"2\\\"": null
      },
      "owner": "ei_dlics_c00228924",
      "platform": "x86_64",
      "queue_id": 10,
      "queue_name": "datasource_connection",
      "queue_resource_type": "vm",
      "queue_type": "sql",
      "resource_id": "26afb850-d3c9-42c1-81c0-583d1163e80f",
      "resource_mode": 0,
      "support_flink_jar_versions": [
        1.17
      ],
      "support_flink_sql_versions": [
        1.17
      ],
      "support_hetu_engine_versions": [
        "2.1.0"
      ],
      "support_opensource_flink_versions": [
        1.12,
        1.15
      ],
      "support_spark_versions": [
        "2.4.5"
      ],
      "used_cu": 6
    }
  ]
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
