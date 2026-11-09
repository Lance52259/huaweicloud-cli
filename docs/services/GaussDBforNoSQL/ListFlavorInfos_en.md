# ListFlavorInfos

This API is used to query all instance specifications under a specified condition.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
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
    optional    string    query    Database type
      - If the value is cassandra, the GeminiDB Cassandra DB instance specifications are queried.
      - If the value is mongodb, the GeminiDB Mongo DB instance specifications are queried.
      - If the value is influxdb, the GeminiDB Influx DB instance specifications are queried.
      - If the value is redis, the GeminiDB Redis DB instance specifications are queried.
      - If this parameter is not transferred, the default value is cassandra.
  --limit
    optional    integer    query    Maximum number of specifications that can be queried
      - Range: 1 to 100.
      - If this parameter is not transferred, the first 100 pieces of specification information can be queried by default.
  --mode
    optional    string    query    - CloudNativeCluster: Specifications of instances with cloud native storage are queried.
    - EnhancedCluster: Specifications of GeminiDB Influx cluster (performance-enhanced) instances with classic storage are queried.
    - If this parameter is not transferred, the specifications of all instances with classic storage are queried.
  --offset
    optional    integer    query    Index offset
      - If offset is set to N, the resource query starts from the N+1 piece of data. The default value is 0, indicating that the query starts from the first piece of data.
      - The value must be a positive integer.
  --product_type
    optional    string    query    Product type.
      - Standard
      - Capacity
    This parameter is mandatory when you query a GeminiDB Redis cluster instance with cloud native storage.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListFlavorInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListFlavorInfos --skeleton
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
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "product_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListFlavorInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].availability_zone.[N]
    array<string>    ID of the AZ that supports this specification
      - This field is discarded and cannot be used.
  flavors.[N].az_status
    object    Status of specifications in an AZ. The value can be:
      - normal,indicates that the specifications are on sale.
      - unsupported,not supported.
      - sellout,indicates that the instance specifications are sold out.
  flavors.[N].engine_name
    string    Engine name
  flavors.[N].engine_version
    string    Engine version
  flavors.[N].ram
    string    Memory size in GB
  flavors.[N].spec_code
    string    Resource specification code.Example: geminidb.cassandra.8xlarge.4
      - geminidb.cassandra indicates GeminiDB Cassandra.
      - 8xlarge.4 indicates the single-node specifications.
  flavors.[N].vcpus
    string    Number of vCPUs
  total_count
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "normal",
        "az2": "unsupported"
      },
      "engine_name": "cassandra",
      "engine_version": "3.11",
      "ram": "16",
      "spec_code": "geminidb.cassandra.xlarge.4",
      "vcpus": "4"
    },
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "unsupported",
        "az2": "normal"
      },
      "engine_name": "cassandra",
      "engine_version": "3.11",
      "ram": "32",
      "spec_code": "geminidb.cassandra.2xlarge.4",
      "vcpus": "8"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
