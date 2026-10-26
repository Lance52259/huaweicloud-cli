# ListEpGroups

Query the list of user groups associated with a enterprise project.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/v1.0/enterprise-projects/5aa119a8-d25b-45a7-8d1b-88e127885635/groups"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects/{{enterprise_project_id}}/groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID.
  --domain_id
    optional    string    query    Tenant ID, which is mandatory when the enterprise project ID is 0.
  --limit
    optional    integer    query    Number of records on each page during a pagination query. The value ranges from 1 to 100 and defaults to 100.
  --name
    optional    string    query    User group name, which supports fuzzy search.
  --sort_dir
    optional    string    query    Sorting direction. The value can be desc or asc. The default value is asc.
  --sort_key
    optional    string    query    Sorting field. The value can only be display_name.
  --start
    optional    integer    query    Start position of a pagination query. The value ranges from 0 to 2147483647 and defaults to 0.
  --vdc_id
    optional    string    query    VDC ID used for querying the list of user groups associated with enterprise projects in the current VDC.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListEpGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListEpGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "enterprise_project_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListEpGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_at": 0,
      "description": "",
      "display_name": "test7292",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "id": "be073b8d84c74d61b404a4f1e04ba404",
      "name": "test7292",
      "roles": [
        {
          "app_name": "SC",
          "catalog": "BASE",
          "cloud_platform": null,
          "description": "Users assigned this permission policy can use ECS.",
          "description_cn": "Users assigned this permission policy can use ECS",
          "display_name": "ECS FullAccess",
          "domain_id": null,
          "domain_name": null,
          "flag": "fine_grained",
          "id": "fd9d9d45df2142b09b439def52ad0ef4",
          "name": "system_all_0",
          "policy": null,
          "tag": "all",
          "type": "XA"
        }
      ],
      "tag": "all",
      "type": "custom",
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_level": 1,
      "vdc_name": "vdc_name"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
