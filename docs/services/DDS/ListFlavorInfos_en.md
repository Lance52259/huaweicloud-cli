# ListFlavorInfos

This API is used to query all DB instance specifications under a specified condition.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_name
    optional    string    query    Specifies the database type. The value is "DDS-Community".
  --engine_version
    optional    string    query    DB version number.
  --limit
    optional    integer    query    Maximum number of specifications that can be queried.
    - Value range: 1-100
    - If this parameter is not transferred, the first 100 pieces of specification information can be queried by default.
  --offset
    optional    integer    query    Specifies the index position.
    If offset is set to N, the resource query starts from the N+1 piece of data.
    The value is 0 by default, indicating that the query starts from the first piece of data.
    The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListFlavorInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListFlavorInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_name": "value",
    "engine_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListFlavorInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Indicates the total number of DB instance specifications.
  flavors.[N].engine_name
    string    Indicates the engine name.
  flavors.[N].type
    string    Indicates the node type. DDS contains the following types of nodes:
    - mongos
    - shard
    - config
    - replica
    - single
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
    Example:["cn-east-2a","cn-east-2b","cn-east-2c"]。
  flavors.[N].engine_versions.[N]
    array<string>    Specifies the DB version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "8",
      "spec_code": "dds.mongodb.c6.xlarge.2.shard",
      "type": "shard",
      "vcpus": "4"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config",
      "vcpus": "2"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.repset",
      "type": "replica",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "64",
      "spec_code": "dds.mongodb.c6.4xlarge.4.single",
      "type": "single",
      "vcpus": "16"
    }
  ],
  "total_count": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
