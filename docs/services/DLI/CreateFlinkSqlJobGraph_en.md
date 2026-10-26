# CreateFlinkSqlJobGraph

This API is used to generate a static stream graph for a Flink SQL job.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/streaming/jobs/{{job_id}}/gen-graph`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    -
  --sql_body
    required    string    body    SQL
  --cu_number
    optional    integer    body    Total number of CUs.
  --flink_version
    optional    string    body    Flink version. Currently, only 1.10 and 1.12 are supported.
  --graph_type
    optional    string    body    Stream graph type. Currently, the following two types of stream graphs are supported: simple_graph: Simplified stream graph job_graph: Static stream graph
  --job_type
    optional    string    body    Only flink_opensource_sql_job job is supported.
  --manager_cu_number
    optional    integer    body    Number of CUs of the management unit.
  --operator_config
    optional    string    body    Operator configurations.
  --parallel_number
    optional    integer    body    Maximum number of concurrent jobs.
  --static_estimator
    optional    boolean    body    Whether to estimate static resources.
  --static_estimator_config
    optional    string    body    Traffic or hit ratio of each operator, which is a character string in JSON format.
  --tm_cus
    optional    integer    body    Number of CUs in a taskManager.
  --tm_slot_num
    optional    integer    body    Number of slots in a taskManager.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateFlinkSqlJobGraph --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateFlinkSqlJobGraph --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cu_number": 1,
    "flink_version": "value",
    "graph_type": "value",
    "job_type": "value",
    "manager_cu_number": 1,
    "operator_config": "value",
    "parallel_number": 1,
    "sql_body": "value",
    "static_estimator": true,
    "static_estimator_config": "value",
    "tm_cus": 1,
    "tm_slot_num": 1
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateFlinkSqlJobGraph --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "",
  "is_success": true,
  "message": "",
  "stream_graph": "{\n  \"nodes\" : [ {\n    \"id\" : 1,\n    \"operator_id\" : \"bc764cd8ddf7a0cff126f51c16239658\",\n    \"type\" : \"Source\",\n    \"contents\" : \"kafkaSource\",\n    \"parallelism\" : 1\n  }, {\n    \"id\" : 2,\n    \"operator_id\" : \"0a448493b4782967b150582570326227\",\n    \"type\" : \"select\",\n    \"contents\" : \"car_id, car_owner, car_brand, car_speed\",\n    \"parallelism\" : 1,\n    \"predecessors\" : [ {\n      \"id\" : 1\n    } ]\n  }, {\n    \"id\" : 4,\n    \"operator_id\" : \"6d2677a0ecc3fd8df0b72ec675edf8f4\",\n    \"type\" : \"Sink\",\n    \"contents\" : \"kafkaSink\",\n    \"parallelism\" : 1,\n    \"predecessors\" : [ {\n      \"id\" : 2\n    } ]\n  } ]\n}"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "JK.1001",
  "error_msg": "Failed to get stream graph:Sql validate error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
