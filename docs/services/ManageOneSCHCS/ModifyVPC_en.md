# ModifyVPC

Modify the name and description.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region
    required    string    header    Indicates a region.
  --X-Language
    optional    string    header    Indicates a language information.
  --vpc_id
    required    string    path    Indicates a VPC ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --description
    optional    string    body    Indicates the new description of a VPC. The value can be a string of 0 to 1024 characters. Angle brackets (<>) are not allowed.
  --name
    optional    string    body    Indicates the new name of a VPC. The value can be a string of 1 to 64 characters, including letters, digits, hyphens (-) and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyVPC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyVPC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyVPC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
