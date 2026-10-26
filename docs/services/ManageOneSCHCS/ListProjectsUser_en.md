# ListProjectsUser

Query users associated with the Project.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/projects/59403875640e460a8a7fd1d52aca3e22/users"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/projects/{{project_id}}/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    This parameter has been discarded. Information about all users associated with the resource space will be returned without pagination.
  --name
    optional    string    query    Username. A string of 1 to 32 characters that can contain letters, digits, underscores, at sign (@), and periods (.).
  --role_tag
    optional    string    query    Indicates the IAM role name list. By default, all roles in the visibility scope are queried.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. The value can be name.
  --start
    optional    integer    query    This parameter has been discarded. Information about all users associated with the resource space will be returned without pagination.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListProjectsUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProjectsUser --skeleton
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
    "role_tag": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListProjectsUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "description": "",
      "domain_id": "cbebd8695e07400d97afedf2a1e96fd9",
      "enabled": "true",
      "id": "9ffabc852acf437b8300fa11d631a4b3",
      "name": "CodeCheck_zts",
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
      "vdc_id": "2eee1435-7074-4a55-83e6-3e14b62f5c20",
      "vdc_name": "CodeCheck_zts"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
