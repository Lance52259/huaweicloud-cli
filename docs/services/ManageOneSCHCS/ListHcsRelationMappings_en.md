# ListHcsRelationMappings

This API is used to query the IDs of the resource lender and borrower.
call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET
"https://ip:port/rest/vdc/v3.2/federation-hcs/relations?type=vdc&local_id=xxx&remote_id=xxx"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/federation-hcs/relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --type
    required    string    query    Indicates the type. The value can be vdc, project, user, group, project-name, all-project or eps.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 500. The default value is 20.
  --local_id
    optional    string    query    Indicates the resource borrower ID.
  --remote_id
    optional    string    query    Indicates the resource lender ID.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListHcsRelationMappings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListHcsRelationMappings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "local_id": "value",
    "remote_id": "value",
    "start": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListHcsRelationMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "relations": [
    {
      "local_id": "a6c903fbb62847c3a1b8d3f7feb9a67e",
      "remotes": [
        {
          "account_id": "2a86ef62-7fbe-462c-88eb-2b0286cfa632",
          "domain_name": "guijie_137_gnvt",
          "remote_id": "872af262f69f49908425744d7e7387f0"
        }
      ]
    },
    {
      "local_id": "b13b3cd7e976443981738d23bd8e065f",
      "remotes": [
        {
          "account_id": "2a86ef62-7fbe-462c-88eb-2b0286cfa632",
          "domain_name": "guijie_137_gnvt",
          "remote_id": "d664d03fb61f419da88d6fefef099cab"
        }
      ]
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
