# ListFlavors

This API is used to query all instance specifications under a specified condition.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/flavors`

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
      - If the value is redis, the GeminiDB Redis instance specifications are queried.
      - If this parameter is not transferred, the default value is cassandra.
  --region
    optional    string    query    Region where the instance is deployed.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListFlavors --cli-profile=profileName --project_id=value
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
