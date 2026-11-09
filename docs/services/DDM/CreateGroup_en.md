# CreateGroup

This API is used to create a group.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --name
    required    string    body    Group name
  --nodes.[N].available_zone
    required    string    body    AZ of the node
  --nodes.[N].subnet_id
    required    string    body    Subnet ID
  --type
    required    string    body    group type. The value can be **rw** (read/write) or **r** (read-only).
  --flavor_id
    optional    string    body    Specification ID of a node
  --flavor_ref
    optional    string    body    Specification ref of a node
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flavor_id": "243a21f1-2e34-4240-b0aa-53236badb84a",
    "flavor_ref": "243a21f1-2e34-4240-b0aa-53236badb84a",
    "name": "gourp-d3ds",
    "nodes": [
      {
        "available_zone": "cn-southwest-244a",
        "subnet_id": "22774dc2-abe8-4435-85b1-c9b997518a5d"
      }
    ],
    "type": "rw"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  group_id
    string    Group ID. This parameter is returned only when pay-per-use instances are created.
  instance_id
    string    DDM Instance ID.
  job_id
    string    Task ID. This parameter is returned only when pay-per-use instances are created.
  order_id
    string    Order ID. This parameter is returned only when yearly/monthly DB instances are created.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "group_id": "b4153b807b1a4f83870bf868fcc4f4ea****",
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
