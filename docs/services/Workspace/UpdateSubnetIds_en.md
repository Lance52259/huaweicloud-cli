# UpdateSubnetIds

Modifies a site service subnet.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/sites/{{site_id}}/subnet-ids`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_id
    required    string    path    Site ID.
  --subnet_ids.[N]
    optional    array<string>    body    Service subnet ID.
  --vpc_config_infos.[N].default_access_vpc
    optional    boolean    body    Whether the default access VPC is used.
  --vpc_config_infos.[N].subnet_ids.[N]
    optional    array<string>    body    Subnet IDs
  --vpc_config_infos.[N].used_subnet_ids.[N]
    optional    array<string>    body    Information about used subnets.
  --vpc_config_infos.[N].vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateSubnetIds --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSubnetIds --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subnet_ids": [
      {}
    ],
    "vpc_config_infos": [
      {
        "default_access_vpc": true,
        "subnet_ids": [
          {}
        ],
        "used_subnet_ids": [
          {}
        ],
        "vpc_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateSubnetIds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
