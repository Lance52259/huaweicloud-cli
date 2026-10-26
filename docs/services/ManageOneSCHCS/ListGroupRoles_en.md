# ListGroupRoles

Querying User Group Rights.

call the sample for curl:

```

curl -v -H "Content-Type:application/json" -X GET
"https://ip:port/rest/vdc/v3.2/groups/02a360946d0c432ead6af207d4221813/roles?limit=10"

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
- Request: `GET /rest/vdc/v3.2/groups/{{group_id}}/roles`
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
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to
    2147483647. The default value is 0.
  --type
    optional    string    query    Assign type (GroupProject,GroupDomain,GroupVDC,GroupResource)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListGroupRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListGroupRoles --skeleton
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
    "start": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "app_name": "SC",
      "assign_type": "GroupDomain",
      "catalog": "VDC",
      "cloud_platform": "private_cloud",
      "description": "Permission to query information about users and resource spaces as well as self-service OM data in the tenant that the user group belongs to",
      "description_cn": "Permission to query information about users and resource spaces as well as self-service OM data in the tenant that the user group belongs to",
      "display_name": "VDC Readonly",
      "domain_id": null,
      "domain_name": null,
      "flag": "",
      "id": "07392ae9c2584a57bb3d61d8648c0ca9",
      "inherit": false,
      "name": "vdc_readonly",
      "policy": null,
      "projects": [],
      "tag": "all",
      "target_id": "8adb5e0ca001436eb909f80b1667f156",
      "target_name": "xxx",
      "type": "XA",
      "vdcs": []
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
