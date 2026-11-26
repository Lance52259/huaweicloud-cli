# ShowKeyUsageFlow

This API is used to query the usage flow diagram of a specified key in the specified key space. The node and edge diagram structure is returned.
- Nodes are grouped by type: **vpc** (VPC nodes, including ECS and CCE subnodes), **custom** (access point nodes), **modelarts** (ModelArts nodes), **policy** (policy nodes), **unknown_node** (unknown start nodes), and **key** (key nodes).
- Edge indicates the usage flow relationship: from the start node to the policy node and from the policy node to the key node.
- This API can only be used to query keys that have recorded usage flow relationships. If a key does not have any usage flow records, an empty node and edge are returned.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/key-spaces/usage-flow`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    query    **Definition**
    Key ID.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --keyspace_id
    required    string    query    **Definition**
    Key space ID.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS ShowKeyUsageFlow --cli-profile=profileName --project_id=value --key_id=value --keyspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].key
    object    **Definition**
    Key node.
    **Range**
    N/A
  edges.[N].source
    string    **Definition**
    Edge start node ID.
    **Range**
    N/A
  edges.[N].target
    string    **Definition**
    Edge end node ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "edges": [
    {
      "source": "string",
      "target": "string"
    }
  ],
  "nodes": [
    {
      "key": {}
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
