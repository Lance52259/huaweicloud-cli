# ModifyPublicIp

This API is used to bind an EIP to a node of an instance or unbind an EIP from the node.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-ip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. To obtain the value, call the API by following Querying Instances and Details. If you do not have an instance, call the API by following Creating an Instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    required    string    path    **Definition**
    Instance node ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    required    string    body    **Definition**
    Operation identifier.
    **Constraints**
    N/A
    **Range**
    - BIND: An EIP is bound.
    - UNBIND: An EIP is unbound.
    **Default Value**
    N/A
  --public_ip
    optional    string    body    **Definition**
    EIP.
    **Constraints**
    This parameter is mandatory when an EIP needs to be bound.
    **Range**
    N/A
    **Default Value**
    N/A
  --public_ip_id
    optional    string    body    **Definition**
    EIP ID.
    **Constraints**
    This parameter is mandatory when an EIP needs to be bound.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ModifyPublicIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ModifyPublicIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "public_ip": "string",
    "public_ip_id": "string"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ModifyPublicIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**
    Task ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
