# ListAllSecurityGroup

Query details about a security group based on a specified ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/internal/securitygroup-list`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    optional    string    body    Indicates the cloud resource pool ID.
  --id
    optional    string    body    Indicates the security group ID used for an exact query.
  --limit
    optional    string    body    Indicates the number of items displayed on each page. The value can only be a positive integer.
  --name
    optional    string    body    Indicates the security group name used for an exact query.
  --project_id
    optional    string    body    Indicates the project ID.
  --region_id
    optional    string    body    Indicates the region ID.
  --start
    optional    string    body    Indicates the start item for the pagination query.
  --user_id
    optional    string    body    Indicates the user ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAllSecurityGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAllSecurityGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "start": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAllSecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_groups": [
    {
      "cloud_infra_id": "cn-global-1",
      "created_at": "2023-01-01T12:00:00Z",
      "description": "Example security group",
      "id": "123",
      "name": "sg.example",
      "project_id": "proj123",
      "region": "FM-REGION-1",
      "updated_at": "2023-01-01T12:00:00Z",
      "user_id": "user123"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
