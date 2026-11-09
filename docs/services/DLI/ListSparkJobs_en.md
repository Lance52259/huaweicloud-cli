# ListSparkJobs

This API is used to obtain the list of batch processing jobs in a queue of a project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/batches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_name
    optional    string    query    Parameter explanation: DLI queue name, if left blank, will retrieve all batch jobs under the current Project (not recommended) Example: cluster1
    Constraints and limitations: Match the string of the regular expression '^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'
    Value range: not have
    Default value: not have
  --end
    optional    integer    query    Parameter explanation: Used to query jobs that start before that time point. The time format is Unix timestamp, in milliseconds Example: 156789546456
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: required: false
  --from
    optional    integer    query    Parameter explanation: The index number of the starting batch processing job, starting from 0 by default Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --job-id
    optional    string    query    Parameter explanation: The ID of the batch job Example: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    Constraints and limitations: Match the string of the regular expression '^[A-Fa-f0-9_-]*$'
    Value range: not have
    Default value: not have
  --job_name
    optional    string    query    Parameter explanation: The name of the batch job Example: dli_test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --order
    optional    string    query    Parameter explanation: Specify the sorting method for jobs Example: DURATION DESC
    Constraints and limitations: not have
    Value range: DURATION DESC DURATION ASC CREATE_TIME_DESC CREATE_TIME_ASC
    Default value: not have
  --queue_name
    optional    string    query    Parameter explanation: queue name Example: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    Constraints and limitations: Match the string of the regular expression '^[A-Fa-f0-9_-]*$'
    Value range: not have
    Default value: not have
  --size
    optional    integer    query    Parameter explanation: Query the quantity of batch processing jobs Example: 1
    Constraints and limitations: not have
    Value range: not have
    Default value: 100
  --start
    optional    integer    query    Parameter explanation: Used to query jobs that start after that time point. The time format is Unix timestamp, in milliseconds Example: 156456784655
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --state
    optional    string    query    Parameter explanation: The status of batch processing jobs Example: Success
    Constraints and limitations: not have
    Value range: Starting (batch job is starting) Running (batch job executing task) Dead (batch job has been exited) Success (batch job execution successful) Recovering (batch job is recovering)
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListSparkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListSparkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "end": 1,
    "from": 1,
    "job-id": "value",
    "job_name": "value",
    "order": "value",
    "queue_name": "value",
    "size": 1,
    "start": 1,
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Parameter explanation: Creation time of batch processing job Example: 1747169165821
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  from
    integer    Parameter explanation: Index number of the starting batch processing job Example: 0
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].appId
    string    Parameter explanation: Backend app ID for batch processing tasks Example: batchsession-1f49b734-757a-419c-9519-7754520cb03c:31309
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].cluster_name
    string    Parameter explanation: The queue where the session is located Example: test
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].create_time
    integer    Parameter explanation: The creation time of the batch. It is a timestamp in milliseconds Example: 1747169165821
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  sessions.[N].duration
    integer    Parameter explanation: Duration of homework execution, in milliseconds Example: 141079
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  sessions.[N].id
    string    Parameter explanation: The ID of the batch job Example: 80ceaff-3cfc-4162-a56f-700031ea4fa91
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].image
    string    Parameter explanation: Customize the image. Format: Organization Name/Image Name:Image Version Example: ceshi/park_general-x86_64:3.3.1-2.3.8.1020240906885119450448000
    Constraints and limitations: Format: Organization Name/Image Name: String of Image Version
    Value range: not have
    Default value: not have
  sessions.[N].kind
    string    Parameter explanation: Batch processing job type, only supports Spark type parameters Example: Spark
    Constraints and limitations: not have
    Value range: spark
    Default value: not have
  sessions.[N].log.[N]
    array<string>    Parameter explanation: Display the last 10 records of the current batch job
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].name
    string    Parameter explanation: The batch name specified by the user during creation cannot exceed 128 characters Example: test_pyFiles
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].owner
    string    Parameter explanation: Batch processing job user Example: ei_dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].proxyUser
    string    Parameter explanation: Proxy user (resource tenant) to which batch processing job belongs Example: tenant1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].queue
    string    Parameter explanation: Used to specify the queue and fill in the queue name of the created DLI Example: gen_native
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  sessions.[N].req_body
    string    Parameter explanation: Request parameter details Example: { \ "jars \": [ \ "spark exemplars_2.11-2.45-h0. cbu. dli. 300.20240725. r1. jar \" ], \ "pyFiles \": [ ], \ "files \": [ ], \ "modelFiles \": [ ], \ "resources \": [ ], \ "modules \": [ ], \ "groups \": [ ], \ "archives \": [ ], \ "queue \": \ "gen0218 \", \ "name \": \ "\", \ "conf \": { }, \ "executors \ gency_urn \": \ "agency \", \ "file \":\“ obs://dli-wzy/package/job/spark/longrunning.py \",\"args\": [ ],\"className\":\"\",\"autoRecovery\":false,\"minRecoveryDelayTime\":10000,\"maxRetryTimes\":20,\"obs_bucket\":\"rain3\",\"image\":\"ceshi/spark_general-x86_64:3.3.1-2.3.8.1020240906885119450448000\",\"feature\":\"custom\",\"spark_version\":\"3.3.1\" }
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  sessions.[N].sc_type
    string    Parameter explanation: The types of computing resources currently accept parameters A, B, and C. If not specified, create according to the minimum type. Example: A
    Constraints and limitations: not have
    Value range: A: Physical resources: 8-core 32GB memory, driverCores：2； executorCores：1； driverMemory：7G； executorMemory：4G； numExecutor：6。 B: 16 core 64G memory, 2, 2, 7G, 8G, 7. C: 32 cores with 128GB of memory, 4, 2, 15GB, 8GB, 14.
    Default value: not have
  sessions.[N].state
    string    Parameter explanation: The status of batch assignments Example: Starting
    Constraints and limitations: not have
    Value range: starting,running,dead,success,recovering
    Default value: not have
  sessions.[N].update_time
    integer    Parameter explanation: update time Example: 1739867996988
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  total
    integer    Parameter explanation: Return the total number of batch jobs Example: 1
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "from": 0,
  "sessions": [
    {
      "appId": "XX",
      "cluster_name": "XX",
      "create_time": 1572260764758,
      "duration": 1185498,
      "id": "XX",
      "kind": "XX",
      "log": [],
      "name": "test",
      "owner": "XX",
      "proxyUser": "XX",
      "queue": "XX",
      "sc_type": "CUSTOMIZED",
      "state": "dead",
      "update_time": 1572261950256
    }
  ],
  "total": 1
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
