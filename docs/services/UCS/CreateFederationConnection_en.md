# CreateFederationConnection

This API is used to create a VPC endpoint for connecting to the federation API server after federation is enabled for a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/connection`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --projectID
    required    string    body    Project ID
  --subnetID
    required    string    body    Network ID of the subnet. The subnet must be in the VPC specified by **vpcID**.
  --vpcID
    required    string    body    VPC ID, which must belong to the project specified by **projectID**.
```

## Examples

1. Run `hcloud UCS CreateFederationConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateFederationConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "projectID": "value",
    "subnetID": "value",
    "vpcID": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateFederationConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    VPC endpoint ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "b8c9c1dc-b10f-4644-bc5f-e557efa63782s"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
