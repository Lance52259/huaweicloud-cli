# CreateGroup

This API is used to create a group.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DDM CreateGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "flavor_id": "value",
    "flavor_ref": "value",
    "name": "value",
    "nodes": [
      {
        "available_zone": "value",
        "subnet_id": "value"
      }
    ],
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
