# ShrinkInstanceNodes

Delete the node of the instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID. You can call the [Query Instance List and Details] (x-wc://file=zh-cn_topic_0000001369935045.xml) API to obtain the value. If you have not applied for an instance, call the [Create Instance] (x-wc://file=zh-cn_topic_0000001369734929.xml) API to create an instance.
  --node_list.[N]
    optional    array<string>    body    Specifies the ID list of nodes to be deleted.
    - Either num or node_list must have a value.
    - If num and node_list are transferred at the same time, the value of node_list is used.
    - The role of the node to be deleted cannot be Primary.
    - For a multi-AZ instance, ensure that at least one node is reserved in each AZ after the node is deleted.
  --num
    optional    integer    body    Number of deleted nodes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ShrinkInstanceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ShrinkInstanceNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "num": 0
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
hcloud DDS ShrinkInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use instances.
  order_id
    string    Order ID. This parameter is returned only for yearly/monthly DB instances.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
