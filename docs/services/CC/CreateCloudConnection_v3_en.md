# CreateCloudConnection

This API is used to create a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connections`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection
    required    object    body    -
  --cloud_connection.name
    required    string    body    Instance name.
  --cloud_connection.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --cloud_connection.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCloudConnection/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnection/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_connection": {
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCloudConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "cloud-connection description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "cloud-connection name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:28:28Z",
    "used_scene": "vpc"
  },
  "request_id": "d793a71f70e9370278b046ae39338393"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
