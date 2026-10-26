# ListVPCs

Query the list of VPCs in a specified project at the tenant side.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/vpcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --id
    optional    string    query    Indicates a VPC ID used for an exact query.
  --limit
    optional    string    query    Indicates the number of items displayed on each page. The value must be a non-negative integer.
  --name
    optional    string    query    Indicates a VPC name used for an exact query.
  --start
    optional    string    query    Indicates the start item for the pagination query. The value must be a non-negative integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVPCs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVPCs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVPCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "vpcs": [
    {
      "create_time": "2019-01-31 09:44:58",
      "description": null,
      "name": "vpc_f128",
      "project_id": "64b1a319210c4b2f9cd3295e8ae9fe3a",
      "region_id": "cn-global-2",
      "tenancy": "2019-03-02 15:59:59",
      "user_id": "666ce2538cd942ce9dfed80d5885f0ae",
      "vpc_id": "dec986af-e87b-4d86-9d79-7e1ff0d8400f"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
