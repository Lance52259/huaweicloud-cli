# ListSlowLogArchives

get slow log archive list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-archive-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp, milliseconds)
  --start_time
    required    integer    query    start time (Unix timestamp, milliseconds)
  --cur_page
    optional    integer    query    Current page number
  --per_page
    optional    integer    query    page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListSlowLogArchives --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSlowLogArchives --skeleton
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
    "cur_page": 1,
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListSlowLogArchives --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  archive_list.[N].id
    integer    ID
  archive_list.[N].file_name
    string    file name
  archive_list.[N].log_start_time
    integer    log start time
  archive_list.[N].log_end_time
    integer    log end time
  archive_list.[N].file_size
    integer    file size
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
