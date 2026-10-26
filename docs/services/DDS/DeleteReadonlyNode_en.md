# DeleteReadonlyNode

After a read-only node is added to a replica set, you can call this API when you need to delete the corresponding read-only node.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/readonly-node`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --node_list.[N]
    required    array<string>    body    Node ID, which is the node whose role value is Readonly obtained from the instance details API.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS DeleteReadonlyNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS DeleteReadonlyNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_list": [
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
hcloud DDS DeleteReadonlyNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use instances.
  order_id
    string    Order ID. This parameter is returned only for yearly/monthly instances.
```

## Output Examples

### Successful response example (HTTP 202)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
