# RunSparkSql

Execute SparkSql Job, this API is asynchronous. After a successful call, it returns the job ID (statement_id）,You can query job execution results through the job status API, see[Show SparkSql Job State](ShowSparkSqlState.xml)。


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/spark-sqls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Client-Token
    optional    string    header    **Parameter Description**: Service transaction ID, used for tracing and problem localization.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --catalog_context
    required    string    body    **Parameter Description**: Catalog context information, used to specify the data catalog and database used by the job.
    **Constraints**: N/A.
  --catalog_context.catalog_name
    required    string    body    **Parameter Description**: Catalog name, used to specify the data catalog used by the job. Can be viewed in the console's Catalog management page, or obtained through the query Catalog list API.
    **Constraints**: N/A.
    **Value Range**: Does not exceed 128 characters.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name, used to specify SparkSql job execution compute engine. Can be viewed in the console's endpoint management page, or obtained through List Endpoints API.
    **Constraints**: N/A.
    **Value Range**: Can only start with a lowercase English letter, consist of lowercase English letters, numbers and hyphens, end with a lowercase English letter or number, with length is 1-63 characters.
    **Default Value**: N/A.
  --statement
    required    string    body    **Parameter Description**: User SQL statement, used to execute SparkSql Job. Supports DDL, DCL, DQL, DML and other SQL types.
    **Constraints**: N/A.
    **Value Range**: Does not exceed 500000 characters.
    **Default Value**: N/A.
  --catalog_context.database_name
    optional    string    body    **Parameter Description**: Default database name, used to specify the default database for job operations. If not specified, the Catalog's default database is used.
    **Constraints**: N/A.
    **Value Range**: Does not exceed 128 characters.
    **Default Value**: N/A.
  --labels.[N].key
    optional    string    body    **Parameter Description**: Tag key, used to identify the classification dimension of the job. e.g.: env, project, etc.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --labels.[N].value
    optional    string    body    **Parameter Description**: Tag value, used to identify the specific classification of the job. e.g.: production, data-analytics, etc.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  --parameters.[N].key
    optional    string    body    **Parameter Description**: Placeholder key, used to identify parameter positions in SQL statements. e.g.: in SQL statements${key}。
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --parameters.[N].value
    optional    string    body    **Parameter Description**: Placeholder value, used to replace placeholders in SQL statements. Based on value_type, the value format differs.
    - STRING: String, e.g.: “xxx”.
    - DECIMAL: Fixed-point number, e.g.: “12.1”.
    - INTEGER: Integer, e.g.: “13”.
    - DATE: Date timestamp, e.g.: “1779188276372”.
    - TIMESTAMP: Timestamp, e.g.: “1779188276372”.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  --parameters.[N].value_type
    optional    string    body    **Parameter Description**: Placeholder type, used to identify the data type of the placeholder value.
    **Constraints**: N/A.
    **Value Range**: 
      - STRING: String type.
      - DECIMAL: Fixed-point number type.
      - INTEGER: Integer type.
      - DATE: Date type.
      - TIMESTAMP: Timestamp type.
    **Default Value**: STRING。
  --spark_config.{*}
    optional    string    body    **Parameter Description**: User-defined Spark parameter configuration, used to optimize job performance. Format is key/value pairs, Key is the parameter name, Value is the parameter value. e.g.: spark.executor.memory=4g。
    **Constraints**: The number of parameter configuration items cannot exceed 100, and each parameter value length does not exceed 1024 characters.
  --timeout
    optional    string    body    **Parameter Description**: Job timeout configuration, used to set job queue and execution timeouts.
    **Constraints**: N/A.
  --timeout.queued_timeout
    optional    integer    body    **Parameter Description**: Job queue timeout, in minutes. If the job has not started running after this time, the job will be marked as queue timeout and failed.
    **Value Range**: 10-180 minutes.
  --timeout.running_timeout
    optional    integer    body    **Parameter Description**: Job execution timeout, in minutes. If the job has not finished after this time, the job will be cancelled and marked as execution timeout.
    **Value Range**: 10-720 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake RunSparkSql --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake RunSparkSql --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalog_context": {
      "catalog_name": "string",
      "database_name": "string"
    },
    "endpoint_name": "string",
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "parameters": [
      {
        "key": "string",
        "value": "string",
        "value_type": "STRING"
      }
    ],
    "spark_config": {
      "{*}": "value"
    },
    "statement": "string",
    "timeout": {
      "queued_timeout": 0,
      "running_timeout": 0
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake RunSparkSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  statement_id
    string    **Parameter Description**: Job ID, used to uniquely identify this SparkSql job. Can query job status and execution results through this ID.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 6c98db52-cac2-4ff1-9a91-b7793e95557d.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
