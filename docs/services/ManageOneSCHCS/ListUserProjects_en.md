# ListUserProjects

This API is used to query resource spaces associated with a user.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/users/02a360946d0c432ead6af207d4221813/projects?start=0&limit=10&rel_projects=true"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|40 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/users/{{user_id}}/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-include-enterprise-projects
    optional    string    header    Whether only the resource spaces associated with enterprise projects are included.
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --filter
    optional    string    query    Filter criterion.The value can be group,user or all (default).
  --is_shared
    optional    string    query    Indicates whether the VPC can be shared. Value true indicates that it can be shared. Value false indicates that it cannot be shared. If Support Shared VPC is set to Yes, users with resource space authorization can use the VPC and subnets created by the administrator in the resource space. Users in different VDCs can access the same VPC to share network resources, which facilitates management and monitoring.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 20.
  --name
    optional    string    query    Name used for fuzzy search. The value is a string of 1 to 64 characters.
  --project_id
    optional    string    query    Indicates the resource space ID, which can contain 1 to 36 characters.
  --region_id
    optional    string    query    Indicates the REGION ID that contains 1 to 64 characters.
  --region_prefix
    optional    boolean    query    Whether the resource spaces with the IDs of their associated regions as the prefixes in their names are returned.
  --rel_projects
    optional    boolean    query    Indicates the relationship between a user and a resource space.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default).
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --tenant_id
    optional    string    query    Indicates the VDC ID that contains 1 to 36 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUserProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUserProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "filter": "value",
    "is_shared": "value",
    "limit": 1,
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "region_prefix": true,
    "rel_projects": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListUserProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "account_id": null,
      "description": "",
      "display_name": "xxxxx",
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": true,
      "iam_project_name": "project2",
      "id": "45c290a4407b4aa8b07a3dbcc6548288",
      "is_shared": "false",
      "level": 1,
      "name": "project2",
      "regions": [
        {
          "region_id": "local-fm",
          "region_name": {
            "en_us": "local-fm",
            "zh_cn": "local-fm_109"
          },
          "region_status": "normal"
        }
      ],
      "role_id": null,
      "role_name": null,
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
