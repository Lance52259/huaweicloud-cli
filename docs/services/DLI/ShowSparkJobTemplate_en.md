# ShowSparkJobTemplate

This API is used to obtain a job template.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    -
```

## Examples

```bash
hcloud DLI ShowSparkJobTemplate --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  body
    string    Template content.
  body.args
    array    Parameters passed to the main class.
  body.auto_recovery
    boolean    Whether to enable the retry function. If enabled, Spark jobs will be automatically retried after an exception occurs. The default value is false.
  body.catalog_name
    string    to access metadata, set this parameter to dli.
  body.className
    string    Java/Spark main class of the batch processing job.
  body.cluster_name
    string    Queue name. Set this parameter to the name of the created DLI queue.
  body.conf
    object    Configuration item for configuring batch processing tasks.
  body.conf.{*}
    object    -
  body.driverCores
    integer    Number of CPU cores of the Spark application driver. This configuration item replaces the default parameter in sc_type.
  body.driverMemory
    string    Driver memory of the Spark application, for example, 2 GB and 2048 MB. This configuration item replaces the default parameter in sc_type. The unit must be provided. Otherwise, the startup fails.
  body.executorCores
    integer    Number of CPU cores of each Executor in the Spark application. This configuration item replaces the default parameter in sc_type.
  body.executorMemory
    string    Executor memory of the Spark application, for example, 2 GB and 2048 MB. This configuration item replaces the default parameter in sc_type. The unit must be provided. Otherwise, the startup fails.
  body.feature
    string    Job feature. Set this parameter to basic for jobs runs o VM queues. Set this parameter to basic, ai, or custom for jobs run on container queues. If you set it to custom, you need to set the image parameter.
  body.file
    string    Name of the package that is of the JAR type and has been uploaded to the DLI resource management system.
  body.files
    array    Name of the package that is of the file type and has been uploaded to the DLI resource management system.
  body.groups
    array    JSON object list, including the user group resource. For details about the format, see the request example. Resource names are not verified. You need to ensure that resource packages with the same names exist in this group.
  body.groups.name
    string    Parameter explanation: User group name Example: group.testdws
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  body.groups.resources
    array    User group resource.
  body.groups.resources.name
    string    Parameter explanation: Resource Name Example: group.tesoddws/gsdbc3.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  body.groups.resources.type
    string    Parameter explanation: Resource type Example: jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  body.image
    string    Custom image. The format is Organization name/Image name:Image version. This parameter is valid only when feature is set to custom. You can use this parameter with the feature parameter to specify a user-defined Spark image for job running. For details about how to use custom images, see the Data Lake Insight User Guide.
  body.jars
    array    Name of the package that is of the JAR type and has been uploaded to the DLI resource management system.
  body.max_retry_times
    integer    Maximum number of retries. The maximum value is 100, and the default value is 20.
  body.modules
    array    Name of the dependent system resource module. You can view the module name by querying all of the resource package APIs.  DLI provides dependent modules for executing datasource jobs. The modules corresponding to different services are as follows:  CloudTable/MRS HBase: sys.datasource.hbase  CloudTable/MRS OpenTSDB: sys.datasource.opentsdb  RDS MySQL: sys.datasource.rds  RDS PostGre: not required  DWS: not required  CSS: sys.datasource.css
  body.name
    string    Batch processing task name. The value contains a maximum of 128 characters.
  body.numExecutors
    integer    Number of Executors in a Spark application. This configuration item replaces the default parameter in sc_type.
  body.obs_bucket
    string    OBS bucket for storing the Spark jobs. Set this parameter when you need to save jobs.
  body.pyFiles
    array    Name of the package that is of the PyFile type and has been uploaded to the DLI resource management system.
  body.queue
    string    Queue name. Set this parameter to the name of the created DLI queue.
  body.resources
    array    JSON object list, including the name and type of the JSON package that has been uploaded to the queue.
  body.resources.name
    string    Parameter explanation: Resource Name Example: group.tesoddws/gsdbc3.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  body.resources.type
    string    Parameter explanation: Resource type Example: jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  body.sc_type
    string    Compute resource type. Currently, resource types A, B, and C are available. If this parameter is not specified, the minimum configuration (type A) is used. Resource types A: Physical resources: 8-core vCPUs and 32 GB memory; driverCores: 2; executorCores: 1; driverMemory: 7 GB; executorMemory: 4 GB; numExecutor: 6 B: 16-core vCPUs and 64 GB memory; driverCores: 2; executorCores: 2; driverMemory: 7 GB, executorMemory: 8 GB; numExecutor: 7 C: 32-core vCPUs and 128 GB memory; driverCores: 4; executorCores: 2; driverMemory: 15 GB; executorMemory: 8 GB; numExecutor: 14
  body.spark_version
    string    Version of the Spark component used by a job. Set this parameter when feature is set to basic or ai. If this parameter is not set, the default Spark component version 2.3.2 is used.
  description
    string    Template description.
  group
    string    Group name.
  id
    string    Template ID.
  language
    string    Language.
  name
    string    Template name.
  owner
    string    Template owner
  type
    string    Template type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "body": {
    "args": [
      "string"
    ],
    "auto_recovery": true,
    "catalog_name": "string",
    "className": "org.apache.spark.examples.SparkPi",
    "cluster_name": "test",
    "conf": {
      "{*}": {}
    },
    "driverCores": 8,
    "driverMemory": "2G",
    "executorCores": 8,
    "executorMemory": "2G",
    "feature": "basic",
    "file": "batchTest/spark-examples_2.11-2.1.0.luxor.jar",
    "files": "[\"count.txt\"]",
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
    "image": "string",
    "jars": [
      "string"
    ],
    "max_retry_times": 0,
    "modules": [
      "string"
    ],
    "name": "TestDemo4",
    "numExecutors": 6,
    "obs_bucket": "string",
    "pyFiles": [
      "string"
    ],
    "queue": "string",
    "resources": [
      {
        "name": "group.tesddws/gsjdbc3.jar",
        "type": "jar"
      }
    ],
    "sc_type": "A",
    "spark_version": "string"
  },
  "description": "string",
  "group": "string",
  "id": "string",
  "language": "string",
  "name": "string",
  "owner": "string",
  "type": "string"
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
