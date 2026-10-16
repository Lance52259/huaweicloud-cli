# ListNodeTypes

This API is used to query the node types supported by DWS.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/node-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DWS ListNodeTypes --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  node_types.[N].spec_name
    string    Name of a node type
  node_types.[N].detail.[N].type
    string    Attribute type
  node_types.[N].detail.[N].value
    string    Attribute value
  node_types.[N].detail.[N].unit
    string    Attribute unit
  node_types.[N].id
    string    Node type ID
  node_types.[N].datastore_type
    string    Product type
    - dws:cloud data warehouse.
    - hybrid:hybrid data warehouse.
    - stream:stream data warehouse.
  node_types.[N].architecture
    string    Architecture type
    - x86.
    - arm.
  node_types.[N].available_zones.[N].code
    string    AZ ID.
  node_types.[N].available_zones.[N].status
    string    Availability status of a node type.
    - normal:The node type is available.
    - sellout:The VM has been sold out.
    - abandon:The node type is unavailable.
  node_types.[N].ram
    integer    Memory size.
  node_types.[N].vcpus
    integer    Number of CPUs.
  node_types.[N].datastores.[N].version
    string    OS kernel version.
  node_types.[N].datastores.[N].attachments.min_cn
    integer    Minimum CNs allowed by the kernel version.
  node_types.[N].datastores.[N].attachments.max_cn
    integer    Maximum CNs allowed by the kernel version.
  node_types.[N].datastores.[N].role
    string    **Parameter Description**:
    Version type.
    **Value Range**:
    - STABLE: Stable version
    - PREVIEW: Preview version
  node_types.[N].volume.type
    string    Disk type. Only SSD is supported.
  node_types.[N].volume.size
    integer    Available disk capacity (GB)
  node_types.[N].elastic_volume_specs.[N].type
    string    Cloud disk type.
  node_types.[N].elastic_volume_specs.[N].step
    integer    Cloud disk size increment.
  node_types.[N].elastic_volume_specs.[N].min_size
    integer    Minimum cloud disk size.
  node_types.[N].elastic_volume_specs.[N].max_size
    integer    Maximum cloud disk size.
  count
    integer    Total number of node types.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "node_types": [
    {
      "architecture": "x86",
      "available_zones": [
        {
          "code": "az1",
          "status": "normal"
        }
      ],
      "datastore_type": "dws",
      "datastores": [
        {
          "attachments": {
            "max_cn": 20,
            "min_cn": 2
          },
          "role": "STABLE",
          "version": "8.1.3.200"
        }
      ],
      "detail": [
        {
          "type": "vCPU",
          "value": "4"
        },
        {
          "type": "LOCAL_DISK",
          "unit": "GB",
          "value": "1675"
        },
        {
          "type": "mem",
          "unit": "GB",
          "value": "32"
        }
      ],
      "elastic_volume_specs": [
        {
          "max_size": 32000,
          "min_size": 100,
          "step": 100,
          "type": "SSD"
        }
      ],
      "id": "ebe532d6-665f-40e6-a4d4-3c51545b6a67",
      "ram": 32,
      "spec_name": "dws.d2.xlarge",
      "vcpus": 4,
      "volume": {
        "size": 160,
        "type": "SSD"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
