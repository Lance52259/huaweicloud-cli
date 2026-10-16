# ShowClusterFlavor

Query the specification details used by the cluster

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/flavor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    cluster ID
  --namespace
    optional    string    query    namespace
```

## Examples

```bash
hcloud DWS ShowClusterFlavor --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavor.id
    string    Specification ID
  flavor.spec_name
    string    Specification code
  flavor.current_node
    integer    Current number of nodes
  flavor.min_node
    integer    Minimum node threshold
  flavor.max_node
    integer    maximum node threshold
  flavor.classify
    string    Specification type
  flavor.datastore_version
    string    Data warehouse version
  flavor.attribute.[N].code
    string    attribute encoding
  flavor.attribute.[N].value
    string    attribute value
  flavor.volume_node.volume_type
    string    Node uses storage type
  flavor.volume_node.volume_num
    integer    Number of disks used by the node
  flavor.volume_node.capacity
    integer    The effective capacity of the node after removing the replica
  flavor.volume_node.volume_size
    integer    The capacity of a single disk stored in the node
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor": {
    "attribute": [
      {
        "code": "cpuNum",
        "value": "4"
      },
      {
        "code": "diskType",
        "value": "SSD"
      },
      {
        "code": "ioGbSec",
        "value": ""
      },
      {
        "code": "localDisk",
        "value": "N"
      },
      {
        "code": "maxQueue",
        "value": ""
      },
      {
        "code": "memSize",
        "value": "32"
      }
    ],
    "classify": "dws",
    "current_node": 3,
    "datastore_version": "8.3.0.201",
    "id": "d60ef487-7aa8-44b7-969a-d543ddc5b96f",
    "max_node": 256,
    "min_node": 3,
    "spec_name": "dwsk2.xlarge",
    "volume_node": {
      "capacity": 100,
      "volume_num": 2,
      "volume_size": 100,
      "volume_type": "SATA"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
