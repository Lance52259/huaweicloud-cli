# CreateEventExportJob

This API is used to deliver an asynchronous task to export attack events.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/event/job/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dump_columns.[N]
    required    array<string>    body    **Definition**
    Name of the column to be exported, which specifies the fields (such as the time, event ID, and attack type) to be exported from the attack event logs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recent
    required    string    body    **Definition**
    Time range for querying logs. **1week**: a one-week period. **1month**: a one-month period.
    **Constraints**
    N/A
    **Range**
    - yesterday
    - today
    - 3days
    - 1week
    - 1month
    
    **Default Value**
    N/A
  --actions.[N]
    optional    array<string>    body    **Definition**
    Protective actions for the query. Only attack events handled with these protective actions (such as block and log) will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --attacks.[N]
    optional    array<string>    body    **Definition**
    Attack types by which you want to query and export only the attack events of the specified types (such as SQL injection and XSS).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --hosts.[N]
    optional    array<string>    body    **Definition**
    Hosts for the query. Only attack events corresponding to these domains will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ids.[N]
    optional    array<string>    body    **Definition**
    IDs of the events you want to query and export the corresponding logs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instances.[N]
    optional    array<string>    body    **Definition**
    Instance list for the query. Only attack events corresponding to these instances will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nactions.[N]
    optional    array<string>    body    **Definition**
    Excluded protective actions for the query. Attack events handled with these protective actions will be excluded from the export result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nattacks.[N]
    optional    array<string>    body    **Definition**
    IDs of the attack events you want to exclude from the query results.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nids.[N]
    optional    array<string>    body    **Definition**
    IDs of the events you want to exclude from the query results.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nrules.[N]
    optional    array<string>    body    **Definition**
    IDs of excluded rules. Events matching these rules will be excluded from the query and export.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nsips.[N]
    optional    array<string>    body    **Definition**
    Excluded source IP address list for the query. Attack events corresponding to these IP addresses will be excluded from the export result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nurls.[N]
    optional    array<string>    body    **Definition**
    Excluded URLs for the query. Attack events related to those URLs will be excluded from the export result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N]
    optional    array<string>    body    **Definition**
    IDs of included rules. Only events matching these rules will be queried and exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sip
    optional    string    body    **Definition**
    Source IP address for fuzzy query. Events containing the specified IP address (fuzzy match) will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sips.[N]
    optional    array<string>    body    **Definition**
    Source IP address list for the query. Only attack events corresponding to these IP addresses will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --url
    optional    string    body    **Definition**
    Attacked URL for fuzzy query. Events containing the specified URL (fuzzy match) will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --urls.[N]
    optional    array<string>    body    **Definition**
    URLs for the query. Only attack events corresponding to these URLs will be exported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateEventExportJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateEventExportJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {}
    ],
    "attacks": [
      {}
    ],
    "dump_columns": [
      {}
    ],
    "hosts": [
      {}
    ],
    "ids": [
      {}
    ],
    "instances": [
      {}
    ],
    "nactions": [
      {}
    ],
    "nattacks": [
      {}
    ],
    "nids": [
      {}
    ],
    "nrules": [
      {}
    ],
    "nsips": [
      {}
    ],
    "nurls": [
      {}
    ],
    "recent": "1week",
    "rules": [
      {}
    ],
    "sip": "string",
    "sips": [
      {}
    ],
    "url": "string",
    "urls": [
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
hcloud WAF CreateEventExportJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the asynchronous task, for example, **RUNNING**, **SUCCESS**, or **FAILED**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  message
    string    **Definition**
    Description of the asynchronous task, which indicates the progress or result of the current task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  job_id
    string    **Definition**
    ID of an asynchronous task, which uniquely identifies the task progress or result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f67a449d22634193a7edd4edb5b29ee5",
  "message": "Checking domain name configuration",
  "status": "RUNNING"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
