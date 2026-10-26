# ListWorkflows

Querying orchestrations.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/moautoops/v1/workflows/workflow-types/{{workflowType}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workflowType
    required    string    path    Indicates the orchestration type. The value can be:
    * custom  (Custom Orchestrations)
    * builtin (Preset Orchestrations)
    * all (All Orchestrations)
  --executePolicy
    optional    string    body    Indicates the execution policy. The value can be:
    * all
    * enable
    * disable
  --id
    optional    string    body    Indicates the orchestration ID. The maximum length is 64 characters.
  --limit
    optional    integer    body    Indicates the number of records displayed per page. The maximum value is 1000.
  --name
    optional    string    body    Indicates the orchestration name. The maximum length is 256 characters.
  --offset
    optional    integer    body    Indicates the number of the starting record.
  --packageName
    optional    string    body    Indicates the package name. The maximum length is 128 characters.
  --privilege
    optional    string    body    Indicates the privilege. The value can be:
    * view
    * operation
  --sceneType
    optional    string    body    Indicates the scenario type. The maximum length is 64 characters.
  --sort
    optional    string    body    Indicates the field for sorting. The fields are as follows:
    * name 
    * updateTime
  --status
    optional    string    body    Indicates the status.The value can be:
    * all (All)
    * publish (Published)
    * develop (Unpublished)
  --systemScope
    optional    string    body    Indicates the system scope. The maximum length is 64 characters.
  --updateUser
    optional    string    body    Indicates the modifier. The maximum length is 64 characters.
  --userIdentity
    optional    string    body    Indicates the orchestration user ID.
  --version
    optional    integer    body    Indicates the version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListWorkflows --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListWorkflows --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "executePolicy": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "packageName": "value",
    "privilege": "value",
    "sceneType": "value",
    "sort": "value",
    "status": "value",
    "systemScope": "value",
    "updateUser": "value",
    "userIdentity": "value",
    "version": 1
  },
  "path": {
    "workflowType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "workflows": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "name": "helloword_py",
      "status": "publish",
      "updateTime": 1535785658554
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
