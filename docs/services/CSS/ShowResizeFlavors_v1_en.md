# ShowResizeFlavors

Query the specifications to which a specified cluster can be changed.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/resize-flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --clusterId
    required    string    query    **Parameter Explanation**:
    ID of the cluster to be queried. For how to obtain, see [Get Cluster ID](css_03_0101.xml).
    **Constraints**:
    Not involved.
    **Value Range**:
    Cluster ID.
    **Default Value**:
    Not involved.
```

## Examples

```bash
hcloud CSS ShowResizeFlavors/v1 --cli-profile=profileName --project_id=value --clusterId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Explanation**:
    Engine type ID.
    **Value Range**:
    Not involved.
  dbname
    string    **Parameter Explanation**:
    Engine name.
    **Value Range**:
    Not involved.
  versions.[N].id
    string    **Parameter Explanation**:
    Engine version ID.
    **Value Range**:
    Not involved.
  versions.[N].name
    string    **Parameter Explanation**:
    Engine version name.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].str_id
    string    **Parameter Explanation**:
    Specification ID.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].cpu
    integer    **Parameter Explanation**:
    Number of CPU cores for the instance.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].ram
    integer    **Parameter Explanation**:
    Memory size of the instance. Unit: GB.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].name
    string    **Parameter Explanation**:
    Specification name.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].region
    string    **Parameter Explanation**:
    Region supported by the node specification.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].diskrange
    string    **Parameter Explanation**:
    Hard disk capacity range of the instance. Unit: GB.
    **Value Range**:
    Not involved.
  versions.[N].flavors.[N].typename
    string    **Parameter Explanation**:
    Node type.
    **Value Range**:
    - ess: Data node.
    - ess-cold: Cold data node.
    - ess-client: Client node.
    - ess-master: Master node.
    - lgs: LogStash node.
  versions.[N].flavors.[N].condOperationStatus
    string    **Parameter Explanation**:
    Specification sales status.
    **Value Range**:
    - normal: Commercially available.
    - sellout: Sold out.
  versions.[N].flavors.[N].localdisk
    string    **Parameter Explanation**:
    Whether it is a local disk.
    **Value Range**:
    - false: Non-local disk specification.
    - true: Local disk specification.
  versions.[N].flavors.[N].edge
    boolean    **Parameter Explanation**:
    Whether it is an edge zone specification.
    **Value Range**:
    - false: Central availability zone specification.
    - true: Edge availability zone specification.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dbname": "elasticsearch",
  "id": "cf7e2c8f-096c-4fcf-b174-1ebe060679fb",
  "versions": [
    {
      "flavors": [
        {
          "condOperationStatus": "normal",
          "cpu": 2,
          "diskrange": "40,800",
          "edge": false,
          "localdisk": "false",
          "name": "ess.spec-2u8g",
          "ram": 8,
          "region": "cn-north-7",
          "str_id": "b58dfcfb-5f73-4f05-8c06-5171b12fd618=",
          "support": true,
          "typename": "ess"
        }
      ],
      "id": "01f53413-0a58-4b0c-848a-f625846bae23",
      "name": "7.10.2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
