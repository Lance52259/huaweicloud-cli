# ListJobDdls

This API is used to query the incremental DDL list by DDL status.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/ddl`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --end_seq_no
    optional    integer    query    End DDL No.
  --limit
    optional    integer    query    Maximum number of records that can be returned. The default value is 10.
  --offset
    optional    integer    query    Offset. The default value is 0, indicating that the records after this offset will be queried.
  --start_seq_no
    optional    integer    query    Start DDL No.
  --status
    optional    integer    query    DDL status. The value **0** indicates that no alarm is generated, and the value **1** indicates that an alarm is generated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListJobDdls/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListJobDdls/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_seq_no": 1,
    "limit": 1,
    "offset": 1,
    "start_seq_no": 1,
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListJobDdls/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ddl_list.[N].seqno
    integer    Unique sequence number of a record.
  ddl_list.[N].checkpoint
    string    Source database position.
  ddl_list.[N].status
    integer    DDL alarm status. **0**: No alarm is generated. **1**: An alarm is generated.
  ddl_list.[N].ddl_timestamp
    integer    DDL execution time on the source database.
  ddl_list.[N].ddl_text
    string    DDL content.
  ddl_list.[N].exe_result
    boolean    DDL execution result. The value **false** indicates that the execution fails, and the value **true** indicates that the execution succeeds.
  ddl_list.[N].record_time
    integer    Time when data is recorded.
  ddl_list.[N].clean_time
    integer    Time when a DDL alarm is cleared.
  count
    integer    Total number of items in the list, which is irrelevant to pagination.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "ddl_list": [
    {
      "checkpoint": "mysql-bin.000006:431;200e3d00-4a57-11ef-8a76-fa163ef2208a:7;200e3d00-4a57-11ef-8a76-fa163ef2208a:1-7",
      "clean_time": 1721897321317,
      "ddl_text": "/* sql from das */ALTER TABLE `test1`.`test1`\n\tADD COLUMN `sex` VARCHAR(32) NULL AFTER `name`",
      "ddl_timestamp": 1721894317000,
      "exe_result": true,
      "record_time": 1721894318544,
      "seqno": 30,
      "status": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
