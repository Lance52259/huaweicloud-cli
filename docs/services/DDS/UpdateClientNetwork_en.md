# UpdateClientNetwork

This API is used to configure cross-CIDR access for the replica set instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/client-network`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --client_network_ranges.[N]
    required    array<string>    body    CIDR block where the client is located. Cross-CIDR access is required only when the CIDR blocks of the client and the replica set instance are different. For example, if the client CIDR block is 192.168.0.0/16 and the replica set instance's CIDR block is 172.16.0.0/24, add the CIDR block 192.168.0.0/16 so that the client can access the replica set instance. This function is available only for replica sets. To ensure the ECS and the DB instance can communicate with each other, configure the connection by referring to VPC Peering Connection Overview.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS UpdateClientNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS UpdateClientNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_network_ranges": [
      {}
    ]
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
hcloud DDS UpdateClientNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
