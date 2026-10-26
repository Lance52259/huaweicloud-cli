# BatchListStructProcess

This API is used to query the DR initialization progress in batches based on the task ID. Virtual IDs cannot be queried.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-struct-process`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Task query request body.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchListStructProcess/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListStructProcess/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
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
hcloud DRS BatchListStructProcess/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].job_id
    string    Task ID.
  results.[N].error_code
    string    Error code.
  results.[N].error_message
    string    Error message.
  results.[N].struct_process.create_time
    string    Data generation time.
  results.[N].struct_process.result.[N].type
    string    Object type.
    **DATABASE**
    **SCHEMA**
    **PACKAGE**
    **TABLE**
    **COLUMN**
    **VIEW**
    **FUNCTION**
    **PROCEDURE**
    **ROUTINE**
    **TRIGGER**
    **INDEX**
    **TABLE_INDEX**: common index, aggregated based on tables
    **TABLE_RENAME_OR_COPY**: table renaming or copying
    **TABLE_STRUCTURE**
    **EVENT**
    **SYNONYM**: specific to SQL Server
    **TYPE**: user-defined type, specific to SQL Server
    **RULE**: specific to SQL Server
    **DEFAULT**: specific to SQL Server
    **PLAN_GUIDE**: execution plan, specific to SQL Server
    **FILE_GROUP**: specific to SQL Server
    **PARTITION_FUNCTION**: specific to SQL Server
    **SHARD_KEY**: specific to MongoDB
    **VALIDATOR**: specific to MongoDB
    **SEQUENCE**
    **MATVIEW**: materialized view
    **PARTITION_SCHEME**: specific to SQL Server
    **ACCOUNT**
    **EXTENSION**: specific to PostgreSQL
    **AGGREGATE**: specific to PostgreSQL
    **MATERIALIZED_VIEW**: specific to PostgreSQL
    **TEXT_SEARCH_DICTIONARY**: specific to PostgreSQL
    **CONVERSION**: specific to PostgreSQL
    **DATA_TYPE**: specific to PostgreSQL
    **TEXT_SEARCH_CONFIGURATION**: specific to PostgreSQL
    **STATISTICS_EXTENSION**: specific to PostgreSQL
    **MEMBERSHIP**: specific to PostgreSQL
    **EVENT_TRIGGER**: specific to PostgreSQL
    **COLLATION**: specific to PostgreSQL
    **TEXT_SEARCH_PARSER**: specific to PostgreSQL
    **PRIVILEGES**: specific to PostgreSQL
    **FOREIGN_KEY**: specific to PostgreSQL
    **ROLE**
  results.[N].struct_process.result.[N].status
    integer    Status.
    **1**: The comparison is in progress. **2**: The comparison is complete.
  results.[N].struct_process.result.[N].src_count
    integer    Number of source objects.
  results.[N].struct_process.result.[N].dst_count
    integer    Number of destination objects.
  results.[N].struct_process.result.[N].start_time
    integer    Start time.
  results.[N].struct_process.result.[N].end_time
    integer    End time.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "struct_process": {
        "create_time": "1608429670521",
        "result": [
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "view"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table_structure"
          },
          {
            "dst_count": 1,
            "end_time": 1608097600000,
            "src_count": 1,
            "start_time": 1608097599000,
            "status": 2,
            "type": "database"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "function"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "procedure"
          },
          {
            "dst_count": 0,
            "end_time": 1608097600000,
            "src_count": 0,
            "start_time": 1608097599000,
            "status": 2,
            "type": "table_indexs"
          }
        ]
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
