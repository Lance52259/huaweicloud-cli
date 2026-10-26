# ListGroupVdcs

Querying vdc list of a User Group.

call the sample for curl:

```

curl -v -H "Content-Type:application/json" -X GET
"https://ip:port/rest/vdc/v3.2/groups/02a360946d0c432ead6af207d4221813/vdcs?limit=10"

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
- Request: `GET /rest/vdc/v3.2/groups/{{group_id}}/vdcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Group ID
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges
    from 1 to 1000. The default value is 100.
  --name
    optional    string    query    VDC name
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion. The value can be level (default), name or create_at.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to
    2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListGroupVdcs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListGroupVdcs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListGroupVdcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 15,
  "vdcs": [
    {
      "create_at": 1704704087000,
      "description": null,
      "domain_id": "3017a9fca36a4077b62125d0378da6a6",
      "domain_name": "domain_th",
      "id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "level": 1,
      "modify_at": 1704704087000,
      "name": "domain_th",
      "upper_vdc_id": "0"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
