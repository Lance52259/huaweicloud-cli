# ListAuditlogs

This API is used to obtain an audit log list.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auditlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Specifies the language.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --end_time
    required    string    query    Specifies the end time. The format of the end time is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. The time span cannot be longer than 30 days.
  --start_time
    required    string    query    Specifies the start time. The format of the start time is "yyyy-MM-ddThh:mm:ssZ".
  --limit
    optional    integer    query    Specifies the number of records to be queried.
    The value ranges from 1 to 100.
    If this parameter is not transferred, the first 100 DB instances are queried by default.
  --node_id
    optional    string    query    Specifies the ID of the node whose audit logs are to be queried.If this parameter is not transferred, the audit logs of all nodes are queried by default. The audit logs of cluster instances are distributed on mongos nodes.
  --offset
    optional    integer    query    Specifies the index position.
    If offset is set to N, the resource query starts from the N+1 piece of data.
    The value is 0 by default, indicating that the query starts from the first piece of data.
    The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListAuditlogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListAuditlogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListAuditlogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_record
    integer    Indicates the total number of records.
  audit_logs.[N].node_id
    string    Indicates the node ID.
  audit_logs.[N].id
    string    Indicates the audit log ID.
  audit_logs.[N].name
    string    Indicates the audit log file name.
  audit_logs.[N].size
    integer    Indicates the size of the audit log in byte.
  audit_logs.[N].start_time
    string    Indicates the start time of the audit log. The format is "yyyy-mm-ddThh:mm:ssZ".
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  audit_logs.[N].end_time
    string    Indicates the end time of the audit log. The format is "yyyy-mm-ddThh:mm:ssZ".
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  total_size
    integer    **Definition:**
    Total size of audit logs used by the current instance, in bytes.
    **Range：**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_logs": [
    {
      "end_time": "2020-12-11T18:17:25+0800",
      "id": "10190012aae94b38a10269b8ad025fc1no02_1607681849871",
      "name": "0a84b6e97780d3271fd0c00f2db42932_audit_log_65d3fe0c50984b35bc1a36e9b7c7de98in02_10190012aae94b38a10269b8ad025fc1no02_1607681849871",
      "node_id": "10190012aae94b38a10269b8ad025fc1no02",
      "size": "2473",
      "start_time": "2020-12-11T18:14:49+0800"
    }
  ],
  "total_record": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
