# ListFlavors

This API is used to query all DB instance specifications under a specified condition.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_name
    optional    string    query    Specifies the database type. The value is DDS-Community.
  --region
    optional    string    query    Specifies the region where the DB instance is deployed.
```

## Examples

```bash
hcloud DDS ListFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].engine_name
    string    Indicates the engine name.
  flavors.[N].type
    string    Indicates the node type. DDS contains the following types of node:
    - mongos
    - shard
    - config
    - replica
    - single
    - readonly
  flavors.[N].vcpus
    string    Indicates the number of vCPUs.
  flavors.[N].ram
    string    Indicates the memory size in gigabyte (GB).
  flavors.[N].spec_code
    string    Indicates the resource specification code.
    Example: dds.mongodb.c6.xlarge.2.shard
    - dds.mongodb: indicates the DDS service.
    - c3.xlarge.2: indicates the performance specification, which is high memory.
    - shard: indicates the node type.
  flavors.[N].az_status
    object    'Indicates the status of specifications in an AZ.'
    Example：["cn-east-2a","cn-east-2b","cn-east-2c"]。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "engine_name": "DDS-Community",
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "ram": "8",
      "spec_code": "dds.mongodb.c6.xlarge.2.shard",
      "type": "shard",
      "vcpus": "4"
    },
    {
      "engine_name": "DDS-Community",
      "ram": "4",
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config",
      "vcpus": "2"
    },
    {
      "engine_name": "DDS-Community",
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.repset",
      "type": "replica",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "ram": "64",
      "spec_code": "dds.mongodb.c6.4xlarge.4.single",
      "type": "single",
      "vcpus": "16"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
