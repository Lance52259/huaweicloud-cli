# ListProducts

This API is used to query the product specifications to configure the product ID (**product_id**).For example, to create a pay-per-use Kafka instance with 100 MB/s bandwidth, locate the section where the value of **bandwidth** is **100MB** under "Hourly" in the response message. Then, the value of **product_id** in the same section is the product ID that should be configured for the Kafka instance.**unavailable_zones** indicates AZs where there are no available resources. If the value is empty, all AZs are available. Otherwise, the AZs listed in the value do not have sufficient resources. Ensure that the AZs where you want to create the instance are not listed here.[For example, in the section where **bandwidth** is **1200MB**, the value of **unavailable_zones** contains **cn-east-2b**, **cn-east-2a**, and **cn-east-2d**, indicating that AZ 1, AZ 2, and AZ 3 in the CN East-Shanghai2 region do not have sufficient resources.](tag:hws)

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --engine
    required    string    query    Message engine. Currently, only Kafka is supported.
```

## Examples

```bash
hcloud Kafka ListProducts --cli-profile=profileName --engine=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  Hourly.[N].name
    string    **Definition**:
    Message engine, which is **kafka**.
    **Range**:
    N/A
  Hourly.[N].version
    string    **Definition**:
    Message engine version.
    **Range**:
    - **1.1.0**
    - **2.3.0**
    - **2.7**
  Hourly.[N].values.[N].detail.[N].tps
    string    **Definition**:
    Maximum number of messages per unit time.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].storage
    string    **Definition**:
    Message storage space.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].partition_num
    string    **Definition**:
    Number of partitions in a Kafka instance.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].product_id
    string    **Definition**:
    Product ID.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].spec_code
    string    **Definition**:
    Flavor ID.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].io.[N].io_type
    string    **Definition**:
    I/O type.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    **Definition**:
    I/O specification.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    **Definition**:
    List of AZs where there are available I/O resources.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    List of AZs where I/O resources are sold out.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].io.[N].volume_type
    string    **Definition**:
    Disk type.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].bandwidth
    string    **Definition**:
    Bandwidth of a Kafka instance.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].ecs_flavor_id
    string    **Definition**:
    Flavor of the corresponding ECS.
    **Range**:
    N/A
  Hourly.[N].values.[N].detail.[N].arch_type
    string    **Definition**:
    Instance architecture type. Currently, only x86 is supported.
    **Range**:
    N/A
  Hourly.[N].values.[N].name
    string    **Definition**:
    Instance type.
    **Range**:
    N/A
  Hourly.[N].values.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Hourly.[N].values.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Monthly.[N].name
    string    **Definition**:
    Message engine, which is **kafka**.
    **Range**:
    N/A
  Monthly.[N].version
    string    **Definition**:
    Message engine version.
    **Range**:
    - **1.1.0**
    - **2.3.0**
    - **2.7**
  Monthly.[N].values.[N].detail.[N].tps
    string    **Definition**:
    Maximum number of messages per unit time.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].storage
    string    **Definition**:
    Message storage space.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].partition_num
    string    **Definition**:
    Number of partitions in a Kafka instance.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].product_id
    string    **Definition**:
    Product ID.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].spec_code
    string    **Definition**:
    Flavor ID.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].io.[N].io_type
    string    **Definition**:
    I/O type.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    **Definition**:
    I/O specification.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    **Definition**:
    List of AZs where there are available I/O resources.
  Monthly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    List of AZs where I/O resources are sold out.
  Monthly.[N].values.[N].detail.[N].io.[N].volume_type
    string    **Definition**:
    Disk type.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].bandwidth
    string    **Definition**:
    Bandwidth of a Kafka instance.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].ecs_flavor_id
    string    **Definition**:
    Flavor of the corresponding ECS.
    **Range**:
    N/A
  Monthly.[N].values.[N].detail.[N].arch_type
    string    **Definition**:
    Instance architecture type. Currently, only x86 is supported.
    **Range**:
    N/A
  Monthly.[N].values.[N].name
    string    **Definition**:
    Name.
    **Range**:
    N/A
  Monthly.[N].values.[N].unavailable_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
  Monthly.[N].values.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ code.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "Hourly": [
    {
      "name": "kafka",
      "values": [
        {
          "available_zones": [
            "xxx"
          ],
          "detail": [
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx"
              ],
              "bandwidth": "100MB",
              "ecs_flavor_id": "s6.large.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                },
                {
                  "available_zones": [],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "300",
              "product_id": "00300-30308-0--0",
              "spec_code": "dms.instance.kafka.cluster.c3.mini",
              "storage": "200",
              "tps": "50000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx"
              ],
              "bandwidth": "300MB",
              "ecs_flavor_id": "c3.medium.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                },
                {
                  "available_zones": [],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "900",
              "product_id": "00300-30310-0--0",
              "spec_code": "dms.instance.kafka.cluster.c3.small.2",
              "storage": "1200",
              "tps": "100000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            }
          ],
          "name": "cluster",
          "unavailable_zones": [
            "xxx",
            "xxx"
          ]
        }
      ],
      "version": "1.1.0"
    }
  ],
  "Monthly": [
    {
      "name": "kafka",
      "values": [
        {
          "available_zones": [
            "xxx"
          ],
          "detail": [
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx"
              ],
              "bandwidth": "100MB",
              "ecs_flavor_id": "s6.large.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                },
                {
                  "available_zones": [],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "300",
              "product_id": "00300-30309-0--0",
              "spec_code": "dms.instance.kafka.cluster.c3.mini",
              "storage": "200",
              "tps": "50000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx"
              ],
              "bandwidth": "300MB",
              "ecs_flavor_id": "c3.medium.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                },
                {
                  "available_zones": [],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "unavailable_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "900",
              "product_id": "00300-30311-0--0",
              "spec_code": "dms.instance.kafka.cluster.c3.small.2",
              "storage": "1200",
              "tps": "100000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            }
          ],
          "name": "cluster",
          "unavailable_zones": [
            "xxx",
            "xxx"
          ]
        }
      ],
      "version": "1.1.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
