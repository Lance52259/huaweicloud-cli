# ShowOperationsListV3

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
- Request: `POST /rest/moautoops/v3/operations/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    single page data volume, max number is 1000, the default value is 10.
  --offset
    optional    integer    query    offset, the default value is 0.
  --sortBy
    optional    string    query    sort param,now support name and updateTime.
  --sortOrder
    optional    string    query    Indicates the sort order. The value can be:
    * desc  (descending)
    * asc (ascending)
  --cloudService
    optional    string    body    cloud service.
  --execEnv
    optional    string    body    Script Execution Environment. The value can be:
    * remote  (remote Operations)
    * local (local Operations)
    * all (All Operations)
  --lastModifiedBy
    optional    string    body    the last person to modify the operation.
  --name
    optional    string    body    Indicates the operation name.
  --operationType
    optional    string    body    Indicates the operation type. The value can be:
    * custom  (Custom Operations)
    * builtin (Preset Operations)
    * all (All Operations)
  --packageName
    optional    string    body    Indicates the package name.
  --status
    optional    string    body    Indicates the status.The value can be:
    * all (All)
    * published (Published)
    * unpublished (Unpublished)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowOperationsListV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowOperationsListV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloudService": "value",
    "execEnv": "value",
    "lastModifiedBy": "value",
    "name": "value",
    "operationType": "value",
    "packageName": "value",
    "status": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowOperationsListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operations": [
    {
      "cloudService": "ManageOn",
      "cloudServiceVersion": "1.0",
      "execEnv": "remote",
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "lastModifiedBy": "bss_adm",
      "lastModifiedTime": 1704197643000,
      "name": "helloword",
      "operationType": "builtin",
      "packageName": "demo",
      "packageVersion": "1.0",
      "status": "published",
      "userIdentity": "mo_es_allocation_shard",
      "version": 0
    },
    {
      "cloudService": "ManageOn",
      "cloudServiceVersion": "1.0",
      "execEnv": "remote",
      "id": "0F46116056654CFEB2496AFEC21D1B29",
      "lastModifiedBy": "bss_adn",
      "lastModifiedTime": 1704197643001,
      "name": "helloword",
      "operationType": "builtin",
      "packageName": "demo",
      "packageVersion": "1.0",
      "status": "published",
      "userIdentity": "mo_es_allocation_shard",
      "version": 0
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
