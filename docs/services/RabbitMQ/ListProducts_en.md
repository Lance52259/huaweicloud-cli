# ListProducts

This API is used to query the product specifications to configure the product ID.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/products`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --engine
    optional    string    query    Message engine. Currently, only RabbitMQ is supported.
```

## Examples

```bash
hcloud RabbitMQ ListProducts --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  Hourly.[N].name
    string    **Definition**:
    Name of the message engine, which is **rabbitmq**.
    **Range**:
    N/A
  Hourly.[N].version
    string    **Definition**
    Version of the message engine.
    **Range**
    [- **3.8.35**](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- **3.12.13**](tag:srg)
    [- **3.13.7**](tag:dt)
    [- **AMQP-0-9-1**](tag:hws,hws_hk,hws_eu)
  Hourly.[N].values.[N].detail.[N].storage
    string    **Definition**:
    Message storage space.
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
    string    **Definition**
    Version of the message engine.
    **Range**
    [- **3.8.35**](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- **3.12.13**](tag:srg)
    [- **3.13.7**](tag:dt)
    [- **AMQP-0-9-1**](tag:hws,hws_hk,hws_eu)
  Monthly.[N].values.[N].detail.[N].storage
    string    **Definition**:
    Message storage space.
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
      "name": "RabbitMQ",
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
              "ecs_flavor_id": "s6.medium.2",
              "io": [
                {
                  "available_zones": [
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                }
              ],
              "product_id": "00300-30109-0--0",
              "spec_code": "dms.instance.rabbitmq.single.c3.2u4g",
              "storage": "100",
              "unavailable_zones": [
                "xxx"
              ],
              "vm_specification": "2vCPUs 4GB"
            }
          ],
          "name": "single",
          "unavailable_zones": [
            "xxx"
          ]
        },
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
              "product_info": [
                {
                  "available_zones": [
                    "xxx"
                  ],
                  "ecs_flavor_id": "c3.medium.4",
                  "io": [
                    {
                      "available_zones": [
                        "xxx"
                      ],
                      "io_type": "normal",
                      "storage_spec_code": "dms.physical.storage.normal",
                      "volume_type": "SATA"
                    }
                  ],
                  "node_num": "3",
                  "product_id": "00300-30209-0--0",
                  "spec_code": "dms.instance.rabbitmq.cluster.c3.4u8g.3",
                  "storage": "300",
                  "unavailable_zones": [
                    "xxx"
                  ]
                }
              ],
              "unavailable_zones": [
                "xxx",
                "xxx"
              ],
              "vm_specification": "4vCPUs 8GB"
            }
          ],
          "name": "cluster",
          "unavailable_zones": [
            "xxx"
          ]
        }
      ],
      "version": "3.8.35"
    }
  ],
  "Monthly": [
    {
      "name": "RabbitMQ",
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
              "ecs_flavor_id": "s6.medium.2",
              "io": [
                {
                  "available_zones": [
                    "xxx"
                  ],
                  "io_type": "normal",
                  "storage_spec_code": "dms.physical.storage.normal",
                  "volume_type": "SATA"
                }
              ],
              "product_id": "00300-30110-0--0",
              "spec_code": "dms.instance.rabbitmq.single.c3.2u4g",
              "storage": "100",
              "unavailable_zones": [
                "xxx"
              ],
              "vm_specification": "2vCPUs 4GB"
            }
          ],
          "name": "single",
          "unavailable_zones": [
            "xxx"
          ]
        },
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
              "product_info": [
                {
                  "available_zones": [
                    "xxx"
                  ],
                  "ecs_flavor_id": "c3.medium.4",
                  "io": [
                    {
                      "available_zones": [
                        "xxx"
                      ],
                      "io_type": "normal",
                      "storage_spec_code": "dms.physical.storage.normal",
                      "volume_type": "SATA"
                    }
                  ],
                  "node_num": "3",
                  "product_id": "00300-30210-0--0",
                  "spec_code": "dms.instance.rabbitmq.cluster.c3.4u8g.3",
                  "storage": "300",
                  "unavailable_zones": [
                    "xxx"
                  ]
                }
              ],
              "unavailable_zones": [
                "xxx"
              ],
              "vm_specification": "4vCPUs 8GB"
            }
          ],
          "name": "cluster",
          "unavailable_zones": [
            "xxx"
          ]
        }
      ],
      "version": "3.8.35"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
