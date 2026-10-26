# CreateAuthorisation

This API is used to grant another account permissions to load your network instances to their cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/authorisations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --authorisation
    required    object    body    -
  --authorisation.cloud_connection_domain_id
    required    string    body    Account ID of the network instance that another account allows you to use.
  --authorisation.cloud_connection_id
    required    string    body    Cloud connection ID.
  --authorisation.instance_id
    required    string    body    ID of the network instance (VPC or virtual gateway).
  --authorisation.instance_type
    required    string    body    Type of an authorized network instance. **vpc** indicates VPCs.
  --authorisation.project_id
    required    string    body    Project ID.
  --authorisation.region_id
    required    string    body    Region ID.
  --authorisation.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --authorisation.name
    optional    string    body    Instance name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateAuthorisation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateAuthorisation/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorisation": {
      "cloud_connection_domain_id": "value",
      "cloud_connection_id": "value",
      "description": "value",
      "instance_id": "value",
      "instance_type": "value",
      "name": "value",
      "project_id": "value",
      "region_id": "value"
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
hcloud CC CreateAuthorisation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "authorisation": {
    "cloud_connection_domain_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T08:03:51Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "instance_type": "vpc",
    "is_loaded_by_cloud_connection": false,
    "name": "",
    "project_id": "XXX",
    "region_id": "region_id",
    "status": "authorized",
    "updated_at": "2022-09-20T08:03:51Z"
  },
  "request_id": "6a1865ef10104295db6e3b641284b3ed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
