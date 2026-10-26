# ListVdcUsers

Querying VDC Users.
In ManageOne later than 8.5.0, a  account (the value of user_type is 4) is returned by default.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET  "https://ip:port/rest/vdc/v3.2/vdcs/{vdc_id}/users"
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
- Request: `GET /rest/vdc/v3.2/vdcs/{{vdc_id}}/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 10.
  --name
    optional    string    query    Indicates the name or alias for fuzzy search. The value can contain 1 to 128 characters.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default).
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVdcUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVdcUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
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
hcloud ManageOneSCHCS ListVdcUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "users": [
    {
      "access_mode": "0",
      "auth_type": "0",
      "create_at": "xxx",
      "description": null,
      "display_name": "",
      "domain_id": "xxx",
      "domain_name": "xxx",
      "enabled": true,
      "group_count": null,
      "id": "xxx",
      "ldap_id": null,
      "login_at": 0,
      "name": "xxx",
      "preseted": false,
      "tag": "all",
      "user_type": null,
      "vdc_id": "xxx",
      "vdc_name": "xxx"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
