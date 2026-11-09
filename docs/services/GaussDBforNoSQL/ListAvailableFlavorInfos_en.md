# ListAvailableFlavorInfos

This API is used to query the instance specifications that can be changed.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
    To obtain the value, call the API for querying instances and details.
    If no instance is available, call the API for creating an instance to create one.
  --limit
    optional    integer    query    Maximum records to be queried.
    The value ranges from 1 to 100.
    If this parameter is not transferred, the first 100 records are queried by default.
    Default value: 100.
  --offset
    optional    integer    query    Index position. The query starts from the next piece of data indexed by this parameter.
    The value must be greater than or equal to 0.
    Default value: 0.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListAvailableFlavorInfos --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current_flavor.az_status.{*}
    string    AZ status
  current_flavor.ram
    string    Memory size in GB
  current_flavor.region_status
    string    Region status.
    This parameter has been deprecated and does not take effect. Ignore and do not use it.
  current_flavor.spec_code
    string    Specification code
  current_flavor.vcpus
    string    Number of CPUs
  instance_id
    string    Instance ID
  instance_name
    string    Instance name
  optional_flavors.list.[N].az_status.{*}
    string    AZ status
  optional_flavors.list.[N].ram
    string    Memory size in GB
  optional_flavors.list.[N].region_status
    string    Region status.
    This parameter has been deprecated and does not take effect. Ignore and do not use it.
  optional_flavors.list.[N].spec_code
    string    Specification code
  optional_flavors.list.[N].vcpus
    string    Number of CPUs
  optional_flavors.total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_flavor": {
    "az_status": {
      "az1xahz": "normal",
      "az2xahz": "unknown",
      "az3xahz": "unknown"
    },
    "ram": "16",
    "region_status": null,
    "spec_code": "geminidb.cassandra.xlarge.4",
    "vcpus": "4"
  },
  "instance_id": "094424666ef04f79a2dfbe9f5b8b31a5in06",
  "instance_name": "geminidb_instance_noreuse_0_ZKv2FSkxgoc3F8bGzsaxNg",
  "optional_flavors": {
    "list": [
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "normal",
          "az4***": "unknown"
        },
        "ram": "8",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.large.4",
        "vcpus": "2"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "32",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.2xlarge.4",
        "vcpus": "8"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "64",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.4xlarge.4",
        "vcpus": "16"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "128",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.8xlarge.4",
        "vcpus": "32"
      }
    ],
    "total_count": 4
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
