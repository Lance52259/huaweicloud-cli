# ShowBinlogParse

View binlog overview

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/show`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --file_name
    required    string    body    binlogFile name
  --cur_page
    optional    integer    body    Page number
  --per_page
    optional    integer    body    Number of records per page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowBinlogParse --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowBinlogParse --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cur_page": 1,
    "file_name": "mysql-bin.000001",
    "per_page": 10
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  event_list.[N].log_name
    string    File name
  event_list.[N].pos
    integer    Location
  event_list.[N].event_type
    string    Event type
  event_list.[N].server_id
    string    Server ID
  event_list.[N].end_log_pos
    integer    End position
  event_list.[N].info
    string    Information
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
