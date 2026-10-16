# ShrinkInstanceNodes

Delete the node of the instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DDS ShrinkInstanceNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ShrinkInstanceNodes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "num": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ShrinkInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
