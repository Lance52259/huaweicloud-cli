# ListAvailableFlavorsDetail

This API is used to query the specifications that a DB instance can be changed to.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/available-flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListAvailableFlavorsDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavor_category.compute_flavor_groups.[N].group_type
    string    **Definition**:
    Performance specification.
    **Range**:
    - normal: Dedicated (1:8).
    - normal2: Dedicated (1:4).
    - armFlavors: Kunpeng dedicated (1:8).
    - exclusive: Dedicated (1:4). Supported only by basic-edition centralized instances.
    - armExclusive: Kunpeng dedicated (1:4). Supported only by basic-edition centralized instances.
    - economical: Economy (1:4).
    - economical2: Economy (1:8).
    - armFlavors2: Kunpeng dedicated (1:4).
    - general: General purpose (1:4).
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].id
    string    **Definition**:
    Specification ID.
    **Range**:
    N/A
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].spec_code
    string    **Definition**:
    Specification code.
    **Range**:
    N/A
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].iaas_code
    string    **Definition**:
    IaaS specification code.
    **Range**:
    N/A
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].vcpus
    string    **Definition**:
    Number of CPU cores.
    **Range**:
    N/A
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].ram
    string    **Definition**:
    Memory size in GB.
    **Range**:
    N/A
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].supported_ipv6
    boolean    **Definition**:
    Whether IPv6 is supported.
    **Range**:
    - true: Supported.
    - false: Not supported.
  flavor_category.compute_flavor_groups.[N].compute_flavors.[N].az_status.{*}
    string    **Definition**:
    Status of the specification in each availability zone.
    **Range**:
    - normal: Normal.
    - sellout: Sold out.
    - unknown: Unknown.
    - unsupported: Not supported.
    - abandon: Abandoned.
  flavor_category.volume_flavors.[N].io_type
    string    **Definition**:
    IO type.
    **Range**:
    - ULTRAHIGH: Ultra-high I/O.
    - ESSD: Extreme SSD.
  flavor_category.volume_flavors.[N].media_type
    string    **Definition**:
    Storage media type.
    **Range**:
    - SAS: High I/O cloud disk.
    - SSD: Ultra-high I/O cloud disk.
    - ESSD: Extreme SSD cloud disk.
  flavor_category.volume_flavors.[N].az_status.{*}
    string    **Definition**:
    Status of the storage specification in each availability zone.
    **Range**:
    - normal: Normal.
    - sellout: Sold out.
    - unknown: Unknown.
    - unsupported: Not supported.
    - abandon: Abandoned.
  flavor_category.volume_flavors.[N].support_compute_group_type.[N]
    array<string>    **Definition**:
    List of compute specification group types supported by the storage specification.
    **Range**:
    N/A
  flavor_category.dec_service_flavors.[N].type_code
    string    **Definition**:
    Type code.
    **Range**:
    N/A
  flavor_category.dec_service_flavors.[N].code
    string    **Definition**:
    Specification code.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor_category": {
    "compute_flavor_groups": [
      {
        "compute_flavors": [
          {
            "az_status": {
              "az1": "normal",
              "az2": "sellout"
            },
            "iaas_code": "iaas.c3.large.2",
            "id": "1f0b4e1d-6f8a-4b2e-9c3d-5e7f8a9b0c1d",
            "max_connections": "1000",
            "qps": "10000",
            "ram": "4",
            "spec_code": "c3.large.2",
            "supported_ipv6": true,
            "tps": "5000",
            "vcpus": "2"
          }
        ],
        "group_type": "normal"
      }
    ],
    "dec_service_flavors": [
      {
        "code": "dec.c3.large.2",
        "type_code": "dec.spec.cpu"
      }
    ],
    "volume_flavors": [
      {
        "az_status": {
          "az1": "normal"
        },
        "io_type": "ULTRAHIGH",
        "media_type": "SSD",
        "support_compute_group_type": [
          "normal",
          "normal2"
        ]
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
