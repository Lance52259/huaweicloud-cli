# ListOperations

Query operations.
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
- Request: `POST /rest/moautoops/v1/operations/operation-types/{{operationType}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operationType
    required    string    path    Indicates the operation type. The value can be:
    * custom  (Custom Operations)
    * builtin (Preset Operations)
    * all (All Operations)
  --condition
    optional    string    body    Indicates the pagination and sorting condition.The format is as follows:
    sort::-updateTime|offset::0|limit::10
  --executePolicy
    optional    string    body    Execution policy.The value can be:
    * all
    * enable
    * disable
  --name
    optional    string    body    Indicates the operation name.The maximum length is 256 characters.
  --packageName
    optional    string    body    Indicates the package name.The maximum length is 128 characters.
  --privilege
    optional    string    body    Indicates the privilege.The value can be:
    * view
    * operation
  --resourceType
    optional    string    body    Indicates the resource type.The value can be:
    * all
    * host
  --status
    optional    string    body    Indicates the status.The value can be:
    * all (All)
    * publish (Published)
    * develop (Unpublished)
  --systemScope
    optional    string    body    Indicates the system scope.The maximum length is 64 characters.
  --updateUser
    optional    string    body    Indicates the modifier.The maximum length is 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListOperations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListOperations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": "value",
    "executePolicy": "value",
    "name": "value",
    "packageName": "value",
    "privilege": "value",
    "resourceType": "value",
    "status": "value",
    "systemScope": "value",
    "updateUser": "value"
  },
  "path": {
    "operationType": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operations": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "name": "helloword",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "C5B72D1287354E738EF1F20731CE2A98",
      "name": "wypauto0901",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "2F2528B6B6404859973BB9E67B724B2A",
      "name": "dsd",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    },
    {
      "id": "25A98D62C29540B4812BF24ED9D3C66B",
      "name": "wyp0831",
      "resourceType": "host",
      "status": "publish",
      "updateTime": 1535785658554
    }
  ],
  "total": 4
}
```

## Common Error Codes

No built-in error code data for this service.
