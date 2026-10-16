# ShowInstanceExtendProductInfo

This API is used to query the product information for instance specification modification.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --engine
    required    string    query    Message engine. Currently supported: **kafka**.
  --type
    required    string    query    [Product edition.
    - **advanced**: premium edition
    - **platinum**: platinum edition
    - **dec**: dedicated cloud edition
    - **exp**: experience edition](tag:hws,hws_hk,ctc,sbc,hk_sbc,cmcc,hws_eu)
```

## Examples

```bash
hcloud Kafka ShowInstanceExtendProductInfo --cli-profile=profileName --project_id=value --instance_id=value --engine=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hourly.[N].name
    string    Message engine, which is **kafka**.
  hourly.[N].version
    string    Version of the message engine. Currently, 1.1.0, 2.3.0, and 2.7 are supported.
  hourly.[N].values.[N].detail.[N].tps
    string    Maximum number of messages per unit time.
  hourly.[N].values.[N].detail.[N].storage
    string    Message storage space.
  hourly.[N].values.[N].detail.[N].partition_num
    string    Number of partitions in a Kafka instance.
  hourly.[N].values.[N].detail.[N].product_id
    string    Product ID.
  hourly.[N].values.[N].detail.[N].spec_code
    string    Specification ID.
  hourly.[N].values.[N].detail.[N].io.[N].io_type
    string    I/O type.
  hourly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    I/O specifications.
  hourly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    List of AZs where there are available I/O resources.
  hourly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    List of AZs where I/O resources are sold out.
  hourly.[N].values.[N].detail.[N].io.[N].volume_type
    string    Disk type.
  hourly.[N].values.[N].detail.[N].bandwidth
    string    Bandwidth of a Kafka instance.
  hourly.[N].values.[N].detail.[N].recommend_max_consGroups
    string    Recommended maximum number of consumer groups of a Kafka instance.
  hourly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].detail.[N].ecs_flavor_id
    string    Flavor of the corresponding ECS.
  hourly.[N].values.[N].detail.[N].arch_type
    string    Instance architecture type. Currently, only x86 is supported.
  hourly.[N].values.[N].name
    string    Instance type.
  hourly.[N].values.[N].unavailable_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].available_zones.[N]
    array<string>    AZ code.
  monthly.[N].name
    string    Message engine, which is **kafka**.
  monthly.[N].version
    string    Version of the message engine. Currently, 1.1.0, 2.3.0, and 2.7 are supported.
  monthly.[N].values.[N].detail.[N].tps
    string    Maximum number of messages per unit time.
  monthly.[N].values.[N].detail.[N].storage
    string    Message storage space.
  monthly.[N].values.[N].detail.[N].partition_num
    string    Number of partitions in a Kafka instance.
  monthly.[N].values.[N].detail.[N].product_id
    string    Product ID.
  monthly.[N].values.[N].detail.[N].spec_code
    string    Specification ID.
  monthly.[N].values.[N].detail.[N].io.[N].io_type
    string    I/O type.
  monthly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    I/O specifications.
  monthly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    List of AZs where there are available I/O resources.
  monthly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    List of AZs where I/O resources are sold out.
  monthly.[N].values.[N].detail.[N].io.[N].volume_type
    string    Disk type.
  monthly.[N].values.[N].detail.[N].bandwidth
    string    Bandwidth of a Kafka instance.
  monthly.[N].values.[N].detail.[N].recommend_max_consGroups
    string    Recommended maximum number of consumer groups of a Kafka instance.
  monthly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].detail.[N].ecs_flavor_id
    string    Flavor of the corresponding ECS.
  monthly.[N].values.[N].detail.[N].arch_type
    string    Instance architecture type. Currently, only x86 is supported.
  monthly.[N].values.[N].name
    string    Instance type.
  monthly.[N].values.[N].unavailable_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].available_zones.[N]
    array<string>    AZ code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hourly": [
    {
      "name": "kafka",
      "values": [
        {
          "available_zones": [
            "xxx",
            "xxx"
          ],
          "detail": [
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "100MB",
              "ecs_flavor_id": "c6.large.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "300",
              "product_id": "00300-30316-0--0",
              "recommend_max_consGroups": "60",
              "spec_code": "kafka.c3.mini.connector",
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
                "xxx",
                "xxx"
              ],
              "bandwidth": "300MB",
              "ecs_flavor_id": "c6.xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "900",
              "product_id": "00300-30340-0--0",
              "recommend_max_consGroups": "300",
              "spec_code": "kafka.c3.small.2.connector",
              "storage": "396",
              "tps": "100000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "600MB",
              "ecs_flavor_id": "c6.2xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "1800",
              "product_id": "00300-30342-0--0",
              "recommend_max_consGroups": "600",
              "spec_code": "kafka.c3.middle.2.connector",
              "storage": "1056",
              "tps": "200000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "1200MB",
              "ecs_flavor_id": "c6.2xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "1800",
              "product_id": "00300-30344-0--0",
              "recommend_max_consGroups": "600",
              "spec_code": "kafka.c3.high.2.connector",
              "storage": "2112",
              "tps": "300000",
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
  "monthly": [
    {
      "name": "kafka",
      "values": [
        {
          "available_zones": [
            "xxx",
            "xxx"
          ],
          "detail": [
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "100MB",
              "ecs_flavor_id": "c6.large.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "300",
              "product_id": "00300-30317-0--0",
              "recommend_max_consGroups": "60",
              "spec_code": "kafka.c3.mini.connector",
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
                "xxx",
                "xxx"
              ],
              "bandwidth": "300MB",
              "ecs_flavor_id": "c6.xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "900",
              "product_id": "00300-30341-0--0",
              "recommend_max_consGroups": "300",
              "spec_code": "kafka.c3.small.2.connector",
              "storage": "396",
              "tps": "100000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "600MB",
              "ecs_flavor_id": "c6.2xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "1800",
              "product_id": "00300-30343-0--0",
              "recommend_max_consGroups": "600",
              "spec_code": "kafka.c3.middle.2.connector",
              "storage": "1056",
              "tps": "200000",
              "unavailable_zones": [
                "xxx",
                "xxx"
              ]
            },
            {
              "arch_type": "X86",
              "available_zones": [
                "xxx",
                "xxx"
              ],
              "bandwidth": "1200MB",
              "ecs_flavor_id": "c6.2xlarge.2",
              "io": [
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "high",
                  "storage_spec_code": "dms.physical.storage.high",
                  "volume_type": "SAS"
                },
                {
                  "available_zones": [
                    "xxx",
                    "xxx"
                  ],
                  "io_type": "ultra",
                  "storage_spec_code": "dms.physical.storage.ultra",
                  "volume_type": "SSD"
                }
              ],
              "partition_num": "1800",
              "product_id": "00300-30345-0--0",
              "recommend_max_consGroups": "600",
              "spec_code": "kafka.c3.high.2.connector",
              "storage": "2112",
              "tps": "300000",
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
