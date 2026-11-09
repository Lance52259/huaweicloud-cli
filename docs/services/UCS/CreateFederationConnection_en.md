# CreateFederationConnection

This API is used to create a VPC endpoint for connecting to the federation API server after federation is enabled for a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/connection`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS CreateFederationConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateFederationConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "projectID": "string",
    "subnetID": "string",
    "vpcID": "string"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS CreateFederationConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
