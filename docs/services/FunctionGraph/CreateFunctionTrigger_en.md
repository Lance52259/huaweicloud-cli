# CreateFunctionTrigger

This API is used to create a trigger.

- Trigger types include timer, APIG, CTS, DDS, DMS, DIS, LTS, OBS, SMN, and Kafka.
- By default, DDS and Kafka triggers are in the DISABLED state, and other triggers are in the ACTIVE state.
- Only timer, DDS, DMS, Kafka, and LTS triggers can be disabled.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/triggers/{{function_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --trigger_type_code
    required    string    body    Trigger type.
    
    - TIMER
    - APIG
    - CTS: Enable CTS first.
    - DDS: Configure a VPC for the function first.
    - DMS: Configure a DMS agency first.
    - DIS: Configure a DIS agency first.
    - LTS: Configure an LTS agency first.
    - OBS
    - KAFKA
  --event_data.Key_encode
    optional    boolean    body    Specifies whether objects are encrypted in an EG OBS trigger (EVENTGRID trigger parameter).
  --event_data.access_password
    optional    string    body    RabbitMQ account password (RabbitMQ trigger parameter). This parameter is mandatory for RabbitMQ triggers.
  --event_data.access_user
    optional    string    body    RabbitMQ username (RabbitMQ trigger parameter).
  --event_data.agency
    optional    string    body    agency (EVENTGRID trigger parameter).
  --event_data.auth
    optional    string    body    Security authentication (APIG trigger parameter). This parameter is mandatory for APIG triggers. 
    - IAM: IAM authentication. Only IAM users are allowed to access the system. The security level is medium.
    - APP: Appkey&Appsecret authentication is used. The security level is high. This authentication mode is recommended.
    - NONE: No authentication mode is used. All users can access the system. This mode is not recommended.
  --event_data.backend_type
    optional    string    body    Backend type of the API (APIG trigger parameter).
  --event_data.batch_size
    optional    integer    body    Batch size: Maximum number of data records that can be processed by the function at a time. This parameter is mandatory for DIS, DDS, Kafka, and RabbitMQ triggers. 
    - DDS trigger: Set the batch size to a value ranging from 1 to 10,000.
    - DIS trigger: Set the batch size to a value ranging from 1 to 10,000.
    - Kafka trigger: Set the batch size to a value ranging from 1 to 1,000.
    - RabbitMQ trigger: Set the batch size to a value ranging from 1 to 1,000.
  --event_data.bucket
    optional    string    body    Bucket name (OBS trigger parameter). The name of the OBS bucket used as the event source cannot be the same as that of an existing bucket of the current user or another user. After being created, the bucket name cannot be modified. This parameter is mandatory for OBS triggers.
  --event_data.channel_id
    optional    string    body    channel id (EVENTGRID trigger parameter).
  --event_data.channel_name
    optional    string    body    channel name (EVENTGRID trigger parameter).
  --event_data.collection_name
    optional    string    body    Collection name (DDS trigger parameter). This parameter is mandatory for DDS triggers.
  --event_data.connect_address
    optional    string    body    Instance IP address (RabbitMQ trigger parameter).
  --event_data.consumer_group_id
    optional    string    body    Consumer group ID (DMS trigger parameter). This parameter is mandatory for DMS triggers.
  --event_data.created_time
    optional    string    body    created time (EVENTGRID trigger parameter).
  --event_data.db_name
    optional    string    body    Database name (DDS trigger parameter). This parameter is mandatory for DDS triggers.
  --event_data.db_password
    optional    string    body    DDS database password (DDS trigger parameter). This parameter is mandatory for DDS triggers.
  --event_data.env_id
    optional    string    body    ID of the environment in which the API has been published (APIG trigger parameter) This parameter is mandatory for APIG triggers.
  --event_data.env_name
    optional    string    body    Environment in which the API is published (APIG trigger parameter). This parameter is mandatory for APIG triggers.
  --event_data.events.[N]
    optional    array<string>    body    Trigger event (OBS trigger parameter). This parameter is mandatory for OBS triggers. 
    - ObjectCreated: all object creation operations, including PUT, POST, COPY, and part assembling
    - Put: Uploads an object using Put.
    - Post: Uploads an object using POST
    - Copy: Copies an object using COPY.
    - CompleteMultipartUpload: Merges parts of a multipart upload.
    - ObjectRemoved: Deletes an object.
    - Delete: Deletes an object by specifying its version ID. -
    - DeleteMarkerCreated: Deletes an object without specifying its version ID.
  --event_data.exchange_name
    optional    string    body    Switch name (RabbitMQ trigger parameter). This parameter is mandatory for RabbitMQ triggers.
  --event_data.func_info.function_urn
    optional    string    body    Function URN. For details, see the function model descriptions.
  --event_data.func_info.invocation_type
    optional    string    body    Execution mode of a function. 
    - sync: synchronous execution
    - async: asynchronous execution
  --event_data.func_info.timeout
    optional    integer    body    Timeout allowed for APIG to request the FunctionGraph service. The unit is in millisecond. This parameter is mandatory for APIG triggers.
  --event_data.func_info.version
    optional    string    body    Function version information.
  --event_data.group_id
    optional    string    body    ID of the group to which the API belongs (APIG trigger parameter). This parameter is mandatory for APIG triggers.
  --event_data.group_name
    optional    string    body    Name of the API group to which the API belongs.
  --event_data.instance_id
    optional    string    body    Instance ID. This parameter is mandatory for DDS, Kafka, and RabbitMQ triggers. 
    - APIG trigger: APIG gateway ID
    - DDS trigger: DB instance ID.
    - Kafka trigger: Kafka instance ID
    - RabbitMQ trigger: RabbitMQ instance ID
  --event_data.is_serial
    optional    string    body    Serial data processing (DIS trigger parameter). If enabled, FunctionGraph pulls data from the stream only after previous data is processed. If disabled, FunctionGraph pulls data from the stream as long as the pull period ends. This parameter is mandatory for DIS triggers.
  --event_data.kafka_connect_address
    optional    string    body    Kafka instance connection address (Kafka trigger parameter).
  --event_data.kafka_password
    optional    string    body    Kafka password (Kafka trigger parameter).
  --event_data.kafka_ssl_enable
    optional    boolean    body    Whether to enable SASL authentication(Kafka trigger parameter).
  --event_data.kafka_user
    optional    string    body    Kafka account name (Kafka trigger parameter).
  --event_data.log_group_id
    optional    string    body    Log group ID (LTS trigger parameter). This parameter is mandatory for LTS triggers.
  --event_data.log_topic_id
    optional    string    body    Log stream ID (LTS trigger parameter). This parameter is mandatory for LTS triggers.
  --event_data.match_mode
    optional    string    body    Matching mode of the API (APIG trigger parameter). This parameter is mandatory for APIG triggers. 
    - SWA: prefix match
    - NORMAL: normal match (absolute match)
  --event_data.max_fetch_bytes
    optional    integer    body    Max fetch bytes (DIS trigger parameter).
  --event_data.name
    optional    string    body    - TIMER trigger: trigger name
    - APIG trigger: API name
    - CTS trigger: Notification name
    - OBS trigger: Event Notification name. The default value is The trigger ID.
  --event_data.operations.[N]
    optional    array<string>    body    Custom operations (CTS trigger parameter). This parameter is mandatory for CTS triggers. 
    CTS collects operation records of subscribed cloud resources. If you create a function with a CTS trigger, collected operation records of specified cloud services will be passed as a parameter to invoke the function.
  --event_data.path
    optional    string    body    Path of the API (APIG trigger parameter). This parameter is mandatory for APIG triggers.
  --event_data.polling_interval
    optional    integer    body    Pull period. This parameter is mandatory for DIS and DMS triggers.
  --event_data.polling_unit
    optional    string    body    Pull period unit (DIS trigger parameter). This parameter is mandatory for DIS triggers. 
    - s: second
    - ms: millisecond
  --event_data.prefix
    optional    string    body    Prefix (OBS trigger parameter). Enter a prefix to limit notifications to objects whose names start with the matching characters.
  --event_data.protocol
    optional    string    body    Request protocol of the API (APIG trigger parameter). This parameter is mandatory for APIG triggers.
  --event_data.queue_id
    optional    string    body    Queue ID (DMS trigger parameter). This parameter is mandatory for DMS triggers.
  --event_data.req_method
    optional    string    body    Request method of the API (APIG trigger parameter). This parameter is mandatory for APIG triggers.
  --event_data.schedule
    optional    string    body    Triggering rule. (timer trigger parameter). This parameter is mandatory for timer triggers. 
    - When the trigger type is Rate, the scheduled rule is used.
    - When the trigger type is Cron, the Cron expression is used.
  --event_data.schedule_type
    optional    string    body    Timer trigger type (timer trigger parameter). This parameter is mandatory for timer triggers.
    - Rate: specifies the frequency (minutes, hours, or days) at which the function is invoked. If the unit is minute, the value cannot exceed 60. If the unit is hour, the value cannot exceed 24. If the unit is day, the value cannot exceed 30.
    - Cron: specifies a Cron expression to periodically invoke a function.
  --event_data.sharditerator_type
    optional    string    body    Starting position (DIS trigger parameter). This parameter is mandatory for DIS triggers. 
    - TRIM_HORIZON: Data is read from the earliest valid record stored in the partition.
    - LATEST: Data is read from the latest record in the partition. This option ensures that the most recent data in the partition is read.
  --event_data.sl_domain
    optional    string    body    Subdomain name allocated by the APIG system by default (APIG trigger parameter).
  --event_data.source_name
    optional    string    body    source name (EVENTGRID trigger parameter).
  --event_data.ssl_enable
    optional    boolean    body    Whether to enable SSL (RabbitMQ trigger parameter).
  --event_data.status
    optional    string    body    trigger status (EVENTGRID trigger parameter).
  --event_data.stream_name
    optional    string    body    Stream name (DIS trigger parameter). This parameter is mandatory for DIS triggers.
  --event_data.suffix
    optional    string    body    Suffix (OBS trigger parameter). Enter a suffix to limit notifications to objects whose names end with the matching characters.
  --event_data.topic_ids.[N]
    optional    array<string>    body    The Kafka topic ID list (Kafka trigger parameter). This parameter is mandatory for Kafka triggers.
  --event_data.topic_urn
    optional    string    body    Topic URN (SMN trigger parameter) This parameter is mandatory for SMN triggers.
  --event_data.trigger_name
    optional    string    body    trigger name (EVENTGRID trigger parameter).
  --event_data.type
    optional    integer    body    API visibility(APIG trigger parameter). This parameter is mandatory for APIG triggers. 
    - 1: public
    - 2: private
  --event_data.user_event
    optional    string    body    Additional information (timer trigger parameter). When the timer trigger triggers the function, the execution event (the event parameter of the function) is 
    {"version": "v1.0",
     "time": "2018-06-01T08:30:00+08:00",
     "trigger_type": "TIMER",
     "trigger_name": "Timer_001",
     "user_event": "Additional information you entered"}.
  --event_data.vhost
    optional    string    body    Virtual host (RabbitMQ trigger parameter).
  --event_type_code
    optional    string    body    Message code.
  --trigger_status
    optional    string    body    Trigger status. Options: ACTIVE and DISABLED.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph CreateFunctionTrigger --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateFunctionTrigger --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_data": {
      "Key_encode": true,
      "access_password": "xxx",
      "access_user": "rabbitmq-user",
      "agency": "xxx",
      "auth": "IAM",
      "backend_type": "FUNCTION",
      "batch_size": 100,
      "bucket": "test-bucket",
      "channel_id": "string",
      "channel_name": "string",
      "collection_name": "collection1",
      "connect_address": "192.168.0.1",
      "consumer_group_id": "3kdb11xxxxxx",
      "created_time": "string",
      "db_name": "testdb",
      "db_password": "xxx",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "events": [
        {}
      ],
      "exchange_name": "exchange1",
      "func_info": {
        "function_urn": "urn:fss:xxxxx:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test2-0:latest",
        "invocation_type": "sync",
        "timeout": 5000,
        "version": "latest"
      },
      "group_id": "fa508db2d5654b8a91ff7axxxxxxxxxxx",
      "group_name": "default",
      "instance_id": "xxx",
      "is_serial": "true",
      "kafka_connect_address": "192.168.1.116,192.168.1.152,192.168.1.78",
      "kafka_password": "xxx",
      "kafka_ssl_enable": true,
      "kafka_user": "kafka-user",
      "log_group_id": "5079xxxx-49xx-4axx-81xx-ab3b9exxxxxx",
      "log_topic_id": "1437xxxx-7fxx-40xx-9exx-e614aaxxxxxx",
      "match_mode": "SWA",
      "max_fetch_bytes": 4194304,
      "name": "xxx",
      "operations": [
        {}
      ],
      "path": "/test-function",
      "polling_interval": 30,
      "polling_unit": "s",
      "prefix": "images/",
      "protocol": "HTTPS",
      "queue_id": "3kdb11xxxxxx",
      "req_method": "ANY",
      "schedule": "3m",
      "schedule_type": "Rate",
      "sharditerator_type": "TRIM_HORIZON",
      "sl_domain": "fa508db2d5654bxxx.apig.{region-id}.xxx.com",
      "source_name": "string",
      "ssl_enable": true,
      "status": "ACTIVE",
      "stream_name": "dis-0130",
      "suffix": "jpg",
      "topic_ids": [
        {}
      ],
      "topic_urn": "urn:smn:{region-id}:{project-id}:{topic-name}",
      "trigger_name": "string",
      "type": 1,
      "user_event": "user test event",
      "vhost": "host1"
    },
    "event_type_code": "MessageCreated",
    "trigger_status": "ACTIVE",
    "trigger_type_code": "TIMER"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph CreateFunctionTrigger --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  trigger_id
    string    Trigger ID.
  trigger_type_code
    string    Trigger type.
    
    - TIMER
    - APIG
    - CTS
    - DDS
    - DMS
    - DIS
    - LTS
    - OBS
    - SMN
    - KAFKA
  trigger_status
    string    Trigger status.
    
    - ACTIVE: enabled
    - DISABLED: disabled
  event_data.name
    string    Trigger name.
  event_data.schedule_type
    string    Timer trigger type (timer trigger parameter). 
    - Rate: specifies the frequency (minutes, hours, or days) at which the function is invoked. If the unit is minute, the value cannot exceed 60. If the unit is hour, the value cannot exceed 24. If the unit is day, the value cannot exceed 30.
    - Cron: specifies a Cron expression to periodically invoke a function.
  event_data.schedule
    string    Triggering rule. (timer trigger parameter). 
    - When the trigger type is Rate, the scheduled rule is used.
    - When the trigger type is Cron, the Cron expression is used.
  event_data.user_event
    string    Additional information (timer trigger parameter). 
    When the timer trigger triggers the function, the execution event (the event parameter of the function) is
    {"version": "v1.0",
     "time": "2018-06-01T08:30:00+08:00",
     "trigger_type": "TIMER",
     "trigger_name": "Timer_001",
     "user_event": "Additional information you entered"}.
  event_data.triggerid
    string    APIG trigger ID (APIG trigger parameter).
  event_data.type
    integer    The API type (APIG trigger parameter). 
    - 1: public
    - 2: private
  event_data.path
    string    Path of the API (APIG trigger parameter).
  event_data.protocol
    string    Request protocol of the API (APIG trigger parameter).
  event_data.req_method
    string    Request mode of the API (APIG trigger parameter).
  event_data.group_id
    string    ID of the group to which the API belongs (APIG trigger parameter).
  event_data.group_name
    string    Name of the group to which the API belongs (APIG trigger parameter).
  event_data.match_mode
    string    Matching mode of the API (APIG trigger parameter). 
    - SWA: prefix match
    - NORMAL: normal match (absolute match)
  event_data.env_name
    string    Environment in which the API is published (APIG trigger parameter).
  event_data.env_id
    string    ID of the environment in which the API has been published (APIG trigger parameter).
  event_data.api_id
    string    API ID (APIG trigger parameter).
  event_data.api_name
    string    API name (APIG trigger parameter).
  event_data.auth
    string    Security authentication (APIG trigger parameter). 
    - IAM: IAM authentication. Only IAM users are allowed to access the system. The security level is medium.
    - APP: Appkey&Appsecret authentication is used. The security level is high. This authentication mode is recommended.
    - NONE: No authentication mode is used. All users can access the system. This mode is not recommended.
  event_data.invoke_url
    string    API calling address (APIG trigger parameter).
  event_data.func_info.function_urn
    string    Function URN. For details, see the function model descriptions.
  event_data.func_info.invocation_type
    string    Execution mode of a function. 
    - sync: synchronous execution
    - async: asynchronous execution
  event_data.func_info.timeout
    integer    Timeout allowed for APIG to request the FunctionGraph service. The unit is in millisecond. This parameter is mandatory for APIG triggers.
  event_data.func_info.version
    string    Function version information.
  event_data.sl_domain
    string    Subdomain name allocated by the APIG system by default (APIG trigger parameter).
  event_data.backend_type
    string    Backend type of the API (APIG trigger parameter).
  event_data.instance_id
    string    Instance ID. This parameter is mandatory for DDS, Kafka, and RabbitMQ triggers. 
    - APIG trigger: APIG gateway ID
    - DDS trigger: DB instance ID.
    - Kafka trigger: Kafka instance ID
    - RabbitMQ trigger: RabbitMQ instance ID
  event_data.roma_app_id
    string    ID of the integration application to which the API belongs (APIG trigger parameter).
  event_data.operations.[N]
    array<string>    Custom operations (CTS trigger parameter). 
    CTS collects operation records of subscribed cloud resources. If you create a function with a CTS trigger, collected operation records of specified cloud services will be passed as a parameter to invoke the function.
  event_data.collection_name
    string    Collection name (DDS trigger parameter).
  event_data.db_name
    string    Database name (DDS trigger parameter).
  event_data.db_password
    string    DDS database password (DDS trigger parameter).
  event_data.db_user
    string    DDS database username (DDS trigger parameter).
  event_data.instance_addrs.[N]
    array<string>    DDS database instance address (DDS trigger parameter).
  event_data.mode
    string    DDS database instance type (DDS trigger parameter). 
    - Sharding: cluster instance
    - ReplicaSet: replica set instance
    - Single: single node instance.
  event_data.batch_size
    integer    Batch size: Maximum number of data records that can be processed by the function at a time. This parameter is mandatory for DIS, DDS, Kafka, and RabbitMQ triggers. 
    - DDS trigger: Set the batch size to a value ranging from 1 to 10,000.
    - DIS trigger: Set the batch size to a value ranging from 1 to 10,000.
    - Kafka trigger: Set the batch size to a value ranging from 1 to 1000.
    - RabbitMQ trigger: Set the batch size to a value ranging from 1 to 1000.
  event_data.queue_id
    string    Queue ID (DMS trigger parameter).
  event_data.consumer_group_id
    string    Consumer group ID (DMS trigger parameter).
  event_data.polling_interval
    integer    Pull period.
  event_data.stream_name
    string    Stream name (DIS trigger parameter).
  event_data.sharditerator_type
    string    Start position (DIS trigger parameter). 
    - TRIM_HORIZON: Data is read from the earliest valid record stored in the partition.
    - LATEST: Data is read from the latest record in the partition. This option ensures that the most recent data in the partition is read.
  event_data.polling_unit
    string    Unit of the pull period (DIS trigger parameter). 
    - s: second
    - ms: millisecond
  event_data.max_fetch_bytes
    integer    Maximum number of bytes to be extracted (DIS trigger parameter).
  event_data.is_serial
    string    Serial Data Processing: If this option is selected, FunctionGraph pulls data from the stream only after previous data is processed. If this option is not selected, FunctionGraph pulls data from the stream as long as the pull period ends.
  event_data.log_group_id
    string    Log group ID (LTS trigger parameter).
  event_data.log_topic_id
    string    Log stream ID (LTS trigger parameter).
  event_data.bucket
    string    Bucket name (OBS trigger parameter). The name of the OBS bucket used as the event source cannot be the same as that of an existing bucket of the current user or another user. After being created, the bucket name cannot be modified.
  event_data.prefix
    string    Prefix (OBS trigger parameter). Enter a prefix to limit notifications to objects whose names start with the matching characters.
  event_data.suffix
    string    Suffix (OBS trigger parameter). Enter a suffix to limit notifications to objects whose names end with the matching characters.
  event_data.events.[N]
    array<string>    Trigger event (OBS trigger parameter). 
    - ObjectCreated: all object creation operations, including PUT, POST, COPY, and part assembling
    - Put: Uploads an object using Put.
    - Post: Uploads an object using POST
    - Copy: Copies an object using COPY.
    - CompleteMultipartUpload: Merges parts of a multipart upload.
    - ObjectRemoved: Deletes an object.
    - Delete: Deletes an object by specifying its version ID.
    - DeleteMarkerCreated: Deletes an object without specifying its version ID.
  event_data.topic_urn
    string    Topic URN (SMN trigger parameter)
  event_data.topic_ids.[N]
    array<string>    The Kafka topic ID list (Kafka trigger parameter).
  event_data.kafka_user
    string    Kafka account name (Kafka trigger parameter).
  event_data.kafka_password
    string    Kafka password (Kafka trigger parameter).
  event_data.kafka_connect_address
    string    Kafka instance connection address (Kafka trigger parameter).
  event_data.kafka_ssl_enable
    boolean    Whether to enable SASL authentication(Kafka trigger parameter).
  event_data.access_password
    string    RabbitMQ account password (RabbitMQ trigger parameter).
  event_data.access_user
    string    RabbitMQ username (RabbitMQ trigger parameter).
  event_data.connect_address
    string    Instance IP address (RabbitMQ trigger parameter).
  event_data.exchange_name
    string    Switch name (RabbitMQ trigger parameter).
  event_data.vhost
    string    Virtual host (RabbitMQ trigger parameter).
  event_data.ssl_enable
    boolean    Whether to enable SSL (RabbitMQ trigger parameter).
  event_data.Key_encode
    boolean    Specifies whether objects are encrypted in an EG OBS trigger (EVENTGRID trigger parameter).
  event_data.agency
    string    agency (EVENTGRID trigger parameter).
  event_data.channel_name
    string    channel name (EVENTGRID trigger parameter).
  event_data.channel_id
    string    channel id (EVENTGRID trigger parameter).
  event_data.source_name
    string    source name (EVENTGRID trigger parameter).
  event_data.created_time
    string    created time (EVENTGRID trigger parameter).
  event_data.status
    string    trigger status (EVENTGRID trigger parameter).
  event_data.trigger_name
    string    trigger name (EVENTGRID trigger parameter).
  event_data.event_types.[N]
    array<string>    event types (EVENTGRID trigger parameter).
  last_updated_time
    string    Latest update time.
  created_time
    string    Time when the trigger was created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_time": "2019-10-29T17:15:53+08:00",
  "event_data": {
    "name": "Timer-cpg3",
    "schedule": "3m",
    "schedule_type": "Rate"
  },
  "last_updated_time": "2019-10-29T17:15:53+08:00",
  "trigger_id": "9a14fae1-78cf-4185-ac7a-429eb6dc41fb",
  "trigger_status": "ACTIVE",
  "trigger_type_code": "TIMER"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
