# CreateV2NetworkConnection

Create Network Connection. Users can create through this API under the specified network configuration Network Connection, inputting connection name, target VPC ID, subnet ID, etc., returning network connection information. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --network_id
    required    string    path    **Parameter Description**: Network ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --dest_subnet_id
    required    string    body    **Parameter Description**: Subnet that needs to establish connection ID, standard UUID.
    **Constraints**: Required.
  --dest_vpc_id
    required    string    body    **Parameter Description**: VPC that needs to establish connection ID, standard UUID.
    **Constraints**: Required.
  --name
    required    string    body    **Parameter Description**: connectionName.
    **Value Range**: Following RFC 1035 specification, lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number. Required, length is1~63。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2NetworkConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2NetworkConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dest_subnet_id": "value",
    "dest_vpc_id": "value",
    "name": "value"
  },
  "path": {
    "network_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2NetworkConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
