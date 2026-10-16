# ShowSparkJob

This API is used to query details about a batch processing job based on the job ID.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/batches/{{batch_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --batch_id
    required    string    path    Parameter explanation: The ID of the batch processing job Example: 0a324461-d9d9-45da-a52a-3b3c7a3d809e
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Examples

```bash
hcloud DLI ShowSparkJob --cli-profile=profileName --project_id=value --batch_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  appId
    string    Parameter explanation: Backend app ID for batch processing tasks Example: batchsession-83ce2d53-8ae4-4afa-a0e2-e71a7aaa015c:30663
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  cluster_name
    string    Parameter explanation: The queue where the batch processing job is located Example: Test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  create_time
    integer    Parameter explanation: The creation time of the batch. It is a timestamp in milliseconds Example: 1747169026784
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  feature
    string    Parameter explanation: Homework characteristics. Indicates the Spark image type used by the user for their assignment. Example: Basic
    Constraints and limitations: not have
    Value range: Basic: Refers to using the basic Spark image provided by DLI Custom: Refers to using a user-defined Spark image Ai: Refers to using the AI image provided by DLI
    Default value: not have
  id
    string    Parameter explanation: Batch job ID Example: 80ceaff-3cfc-4162-a56f-700031ea4fa91
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  image
    string    Parameter explanation: Customize the image. Format:
      Organization Name/Image Name: Image Version
    Example:
      DLI/Spark: 2.4.8
    
    Constraints and limitations: Format:
      Organization Name/Image Name: String of Image Version
    
    Value range: not have
    Default value: not have
  kind
    string    Parameter explanation: Batch processing job type, only supports Spark type parameters Example: Spark
    Constraints and limitations: not have
    Value range: spark
    Default value: not have
  log
    array    Parameter explanation: Display the last 10 records of the current batch job
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  name
    string    Parameter explanation: The batch name specified by the user during creation cannot exceed 128 characters Example: testsparksdhd_smn
    Constraints and limitations: A string of no more than 128 characters
    Value range: not have
    Default value: not have
  owner
    string    Parameter explanation: Batch processing job user Example: ei-d lics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  proxyUser
    string    Parameter explanation: Proxy user (resource tenant) to which batch processing job belongs Example: tenant1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queue
    string    Parameter explanation: Used to specify the queue and fill in the queue name of the created DLI Example: genzy_520
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  req_body
    string    Parameter explanation: Request parameter details Example: { \ "jars \": [ ], \ "pyFiles \": [ ], \ "files \": [ ], \ "modelFiles \": [ ], \ "resources \": [ ], \ "modules \": [ ], \ "groups \\“ obs://qinzhuo/spark-examples_2.11-2.1.0.luxor.jar \",\"args\": [ ],\"className\":\"org.apache.spark.examples.SparkPi\",\"autoRecovery\":false,\"minRecoveryDelayTime\":10000,\"maxRetryTimes\":20,\"obs_bucket\":\"rain3\",\"feature\":\"basic\",\"spark_version\":\"3.3.1\" }
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  sc_type
    string    Parameter explanation: Types of computing resources. When customizing, return 'Consumed' Example: Customized
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  spark_version
    string    Parameter explanation: The version number of the Spark component used in the homework should be filled in when "feature" is "basic" or "ai". If not filled in, the default Spark component version number 2.3.2 will be used Example: 2.3.2
    Constraints and limitations: not have
    Value range: not have
    Default value: 2.3.2
  state
    string    Parameter explanation: The status of batch assignments Example: Starting
    Constraints and limitations: not have
    Value range: Starting: Starting Running: Executing task Dead: Session has exited Success: The session stopped successfully Recovering: recovering in progress
    Default value: not have
  update_time
    integer    Parameter explanation: update time Example: 1747362066342
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appId": "batch-session-83ce2d53-8ae4-4afa-a0e2-e71a7aaa015c:30663",
  "cluster_name": "test",
  "create_time": 0,
  "feature": "string",
  "id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "image": "dli/spark:2.4.8",
  "kind": "spark",
  "log": [
    "string"
  ],
  "name": "testsparksdhd_smn",
  "owner": "ei_dlics_d00352431",
  "proxyUser": "tenant1",
  "queue": "genzy_520",
  "req_body": "{\\\"jars\\\":[],\\\"pyFiles\\\":[],\\\"files\\\":[],\\\"modelFiles\\\":[],\\\"resources\\\":[],\\\"modules\\\":[],\\\"groups\\\":[],\\\"archives\\\":[],\\\"queue\\\":\\\"general_0509\\\",\\\"name\\\":\\\"testsparkjar43535\\\",\\\"conf\\\":{},\\\"execution_agency_urn\\\":\\\"agency\\\",\\\"file\\\":\\\"obs://qinzhuo/spark-examples_2.11-2.1.0.luxor.jar\\\",\\\"args\\\":[],\\\"className\\\":\\\"org.apache.spark.examples.SparkPi\\\",\\\"autoRecovery\\\":false,\\\"minRecoveryDelayTime\\\":10000,\\\"maxRetryTimes\\\":20,\\\"obs_bucket\\\":\\\"rain3\\\",\\\"feature\\\":\\\"basic\\\",\\\"spark_version\\\":\\\"3.3.1\\\"}",
  "sc_type": "CUSTOMIZED",
  "spark_version": "2.3.2",
  "state": "starting",
  "update_time": 1747362066342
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
