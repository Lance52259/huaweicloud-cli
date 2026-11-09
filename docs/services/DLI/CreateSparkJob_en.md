# CreateSparkJob

This API is used to create a batch processing job in a queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/batches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --USER-ID
    optional    string    header    Parameter explanation: user id Example: 48cc2c48765f481480c7db940d6409d1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --className
    required    string    body    Parameter explanation: Java/Spark main class for batch processing jobs Example: org.apache.spark.examples.SparkPi
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --file
    required    string    body    Parameter explanation: The user has uploaded the resource package name of type jar to the DLI resource management system Example: batchTest/park-eamples_2.11-2.1.0.luxor.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --args.[N]
    optional    array<string>    body    Parameter explanation: Pass in the parameters of the main class Example: -o result.txt
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --auto_recovery
    optional    boolean    body    Parameter explanation: Is the retry function enabled? If it is enabled, it can automatically retry after Spark job fails abnormally Example: false
    Constraints and limitations: not have
    Value range: true, false
    Default value: false
  --catalog_name
    optional    string    body    to access metadata, set this parameter to dli.
  --cluster_name
    optional    string    body    Parameter explanation: Used to specify the queue and fill in the queue name of the created DLI Example: Test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --conf.{*}
    optional    object    body    Parameter explanation: Batch configuration item
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --driverCores
    optional    integer    body    Parameter explanation: The number of CPU cores for Spark application driver. This configuration item will replace the default parameters corresponding to sc_date Example: 8
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --driverMemory
    optional    string    body    Parameter explanation: Driver memory for Spark applications, with parameter configurations such as 2GB and 2048MB. This configuration item will replace the default parameter corresponding to "scotype", and must be used with units, otherwise it will fail to start Example: 2G
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --execution_agency_urn
    optional    string    body    Parameter explanation: The agency name authorized to DLI. This parameter is supported for configuration in the Spark 3.3.1 version. Example: agency
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --executorCores
    optional    integer    body    Parameter explanation: The number of CPU cores per Executor in Spark applications. This configuration item will replace the default parameters corresponding to sc_date Example: 8
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --executorMemory
    optional    string    body    Parameter explanation: Executor memory for Spark applications, with parameter configurations such as 2GB and 2048MB. This configuration item will replace the default parameter corresponding to "scotype", and must be used with units, otherwise it will fail to start. Example: 2G
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --feature
    optional    string    body    Parameter explanation: Job characteristics: Jobs run on VM queues and support basic, AI, and custom on container queues. When filling in custom, the image parameter needs to be filled in at the same time Example: basic
    Constraints and limitations: not have
    Value range: basic (Basic type) ai (AI enhanced) custom (customized type)
    Default value: not have
  --files.[N]
    optional    array<string>    body    Parameter explanation: The user has uploaded the file type resource package name to the DLI resource management system Example: ["count. txt"]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --groups.[N].name
    optional    string    body    Parameter explanation: User group name Example: group.testdws
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --groups.[N].resources.[N].name
    optional    string    body    Parameter explanation: Resource Name Example: group.tesoddws/gsdbc3.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --groups.[N].resources.[N].type
    optional    string    body    Parameter explanation: Resource type Example: jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --image
    optional    string    body    Parameter explanation: Customize the image. The format is:
      organization name/image name: image version. When the user sets "feature" to "custom", this parameter takes effect. Users can specify the use of custom Spark images for job execution by using them in conjunction with the "feature" parameter. For how to use custom images, please refer to the "Data Lake Exploration User Guide"
    Example: ceshi/park_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.transmitter flow
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --jars.[N]
    optional    array<string>    body    Parameter explanation: The user has uploaded a package name of type jar to the DLI resource management system. It also supports specifying OBS paths, such as obs://bucket name/package name Example: obs://cwk/jars/com/example/demo
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --max_retry_times
    optional    integer    body    Parameter explanation: max retries Example: 100
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: false
  --modules.[N]
    optional    array<string>    body    Parameter explanation: The dependent system resource module name can be viewed by querying all resource package interfaces for specific module names. The DLI system provides dependency modules for executing cross source jobs, and the module lists corresponding to different services are as follows: CloudTable/MRS HBase: sys.datasource.hbase CloudTable/MRS OpenTSDB: sys.datasource.opentsdb RDS MySQL: sys.datasource.rds RDS PostGre: No need to select DWS: No need to select CSS: sys.datasource.css Example: ["sys.datasource.hbase", "sys.datasource.rds"]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --name
    optional    string    body    Parameter explanation: Batch name specified by the user during creation Example: TestDemo4
    Constraints and limitations: A string of no more than 128 characters
    Value range: not have
    Default value: not have
  --numExecutors
    optional    integer    body    Parameter explanation: The number of Executors for Spark applications. This configuration item will replace the default parameters corresponding to sc_date Example: 6
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --obs_bucket
    optional    string    body    Parameter explanation: Save the obs bucket for Spark jobs, configure this parameter when saving jobs Example: rain3
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --pyFiles.[N]
    optional    array<string>    body    Parameter explanation: The user has uploaded a resource package name of type pyFile to the DLI resource management system. It also supports specifying OBS paths, such as obs://bucket name/package name Example: obs://cwk/py/com/example/demo
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --queue
    optional    string    body    Parameter explanation: Used to specify the queue and fill in the queue name of the created DLI Example: gen_native
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --resources.[N].name
    optional    string    body    Parameter explanation: Resource Name Example: group.tesoddws/gsdbc3.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --resources.[N].type
    optional    string    body    Parameter explanation: Resource type Example: jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --sc_type
    optional    string    body    Parameter explanation: The types of computing resources currently accept parameters A, B, and C. If not specified, create according to the minimum type. Example: A
    Constraints and limitations: not have
    Value range: A: Physical resources: 8-core 32GB memory, driverCores：2； executorCores：1； driverMemory：7G； executorMemory：4G； numExecutor：6。 B: 16 core 64G memory, 2, 2, 7G, 8G, 7. C: 32 cores with 128GB of memory, 4, 2, 15GB, 8GB, 14.
    Default value: not have
  --spark_version
    optional    string    body    Parameter explanation: The homework uses the version number of the Spark component, which should be filled in when the feature is "basic" or "ai". If not filled in, the default Spark component version number 2.3.2 will be used Example: 2.3.2
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateSparkJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateSparkJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "args": [
      {}
    ],
    "auto_recovery": false,
    "catalog_name": "dli",
    "className": "org.apache.spark.examples.SparkPi",
    "cluster_name": "test",
    "conf": {
      "{*}": "value"
    },
    "driverCores": 8,
    "driverMemory": "2G",
    "execution_agency_urn": "agency",
    "executorCores": 8,
    "executorMemory": "2G",
    "feature": "basic",
    "file": "batchTest/spark-examples_2.11-2.1.0.luxor.jar",
    "files": [
      {}
    ],
    "groups": [
      {
        "name": "group.tesddws",
        "resources": [
          {
            "name": "group.tesddws/gsjdbc3.jar",
            "type": "jar"
          }
        ]
      }
    ],
    "image": "ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow",
    "jars": [
      {}
    ],
    "max_retry_times": 100,
    "modules": [
      {}
    ],
    "name": "TestDemo4",
    "numExecutors": 6,
    "obs_bucket": "rain3",
    "pyFiles": [
      {}
    ],
    "queue": "gen_native",
    "resources": [
      {
        "name": "group.tesddws/gsjdbc3.jar",
        "type": "jar"
      }
    ],
    "sc_type": "A",
    "spark_version": "2.3.2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateSparkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  appId
    string    Parameter explanation: Backend app ID for batch processing tasks Example: batch session ca2a4042-0db9-45ab-bc7f-ae6a56846348:30671
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  cluster_name
    string    Parameter explanation: The queue where the session is located
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  create_time
    integer    Parameter explanation: The creation time of the batch. It is a timestamp in milliseconds
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  duration
    integer    Parameter explanation: Duration of homework execution, in milliseconds Example: 213038
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  id
    string    Parameter explanation: Batch job ID Example: 80ceaff-3cfc-4162-a56f-700031ea4fa91
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  image
    string    Parameter explanation: Customize the image. Format:
      Organization Name/Image Name:Image Version
    Example: ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  kind
    string    Parameter explanation: Batch processing job type, only supports Spark type parameters Example: Spark
    Constraints and limitations: not have
    Value range: spark
    Default value: not have
  log.[N]
    array<string>    Parameter explanation: Display the last 10 records of the current batch job
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  name
    string    Parameter explanation: The batch name specified by the user during creation cannot exceed 128 characters Example: test_stpark
    Constraints and limitations: A string of no more than 128 characters
    Value range: not have
    Default value: not have
  owner
    string    Parameter explanation: Batch processing job user Example: ei-dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  proxyUser
    string    Parameter explanation: Proxy user (resource tenant) to which batch processing job belongs Example: tenant1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queue
    string    Parameter explanation: Used to specify the queue and fill in the queue name of the created DLI Example: gen0218
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sc_type
    string    Parameter explanation: The types of computing resources currently accept parameters A, B, and C. If not specified, create according to the minimum type. Example: A
    Constraints and limitations: not have
    Value range: A: Physical resources: 8-core 32GB memory, driverCores：2； executorCores：1； driverMemory：7G； executorMemory：4G； numExecutor：6 B: 16 core 64G memory, 2, 2, 7G, 8G, 7 C: 32 cores with 128GB of memory, 4, 2, 15GB, 8GB, 14
    Default value: not have
  state
    string    Parameter explanation: The status of batch assignments Example: Starting
    Constraints and limitations: not have
    Value range: Starting: Starting Running: Executing task Dead: Session has exited Success: The session stopped successfully Recovering: recovering in progress
    Default value: not have
  update_time
    integer    Parameter explanation: The update time for batch processing tasks. It is a timestamp in milliseconds Example: 1739867779341
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "appId": "batch-session-ca2a4042-0db9-45ab-bc7f-ae6a56846348:30671",
  "cluster_name": "test",
  "create_time": 0,
  "duration": 213038,
  "id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "image": "ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow",
  "kind": "spark",
  "log": [
    "string"
  ],
  "name": "test_spark",
  "owner": "ei_dlics_d00352431",
  "proxyUser": "tenant1",
  "queue": "gen0218",
  "sc_type": "A",
  "state": " starting",
  "update_time": 1739867779341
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
