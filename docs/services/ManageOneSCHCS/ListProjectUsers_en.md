# ListProjectUsers

This API is used to query users associated with a resource space.
This API has been discarded. It can be replaced by GET /rest/vdc/v3.1/projects/{project_id}/users.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/projects/59403875640e460a8a7fd1d52aca3e22/users?start=0&limit=10"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/projects/{{project_id}}/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 20.
  --name
    optional    string    query    Username. A string of 1 to 128 characters that can contain letters, digits, underscores, at sign (@), and periods (.).
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. The value can be name or userPermission.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListProjectUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProjectUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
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
hcloud ManageOneSCHCS ListProjectUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "areacode": "",
      "description": "xxx",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "email": "",
      "enabled": "true",
      "id": "bebd99869c1d4eacb45c96deaa3ae136",
      "lock_at": "1699932209000",
      "name": "itfc-user3",
      "phone": "",
      "roles": [
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "XA"
        },
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager",
          "user_role_type": "AX"
        }
      ],
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_name": "vdc_name"
    }
  ],
  "total": 8
}
```

## Common Error Codes

No built-in error code data for this service.
