# ListProducts

在创建实例时，需要配置订购的产品ID（即product_id），可通过该接口查询产品规格。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --engine
    optional    string    query    **参数解释**：
    消息引擎的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    rabbitmq：RabbitMQ引擎。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RabbitMQ ListProducts --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  Hourly.[N].name
    string    **参数解释**：
    消息引擎的名称，该字段显示为rabbitmq。
    **取值范围**：
    不涉及。
  Hourly.[N].version
    string    **参数解释**：
    消息引擎的版本。
    **取值范围**：
    [- 3.8.35](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- 3.12.13](tag:srg)
    [- 3.13.7](tag:dt)
    [- AMQP-0-9-1](tag:hws,hws_hk,hws_eu)
  Hourly.[N].values.[N].detail.[N].storage
    string    **参数解释**：
    消息存储空间。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].product_id
    string    **参数解释**：
    产品ID。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].spec_code
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].io.[N].io_type
    string    **参数解释**：
    IO类型。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    **参数解释**：
    IO规格。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    **参数解释**：
    IO未售罄的可用区列表。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    IO已售罄的不可用区列表。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].io.[N].volume_type
    string    **参数解释**：
    磁盘类型。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].ecs_flavor_id
    string    **参数解释**：
    该产品规格对应的虚拟机规格。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].arch_type
    string    **参数解释**：
    实例规格架构类型。当前仅支持X86。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].name
    string    **参数解释**：
    实例类型。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Monthly.[N].name
    string    **参数解释**：
    消息引擎的名称，该字段显示为kafka。
    **取值范围**：
    不涉及。
  Monthly.[N].version
    string    **参数解释**：
    消息引擎的版本。
    **取值范围**：
    [- 3.8.35](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- 3.12.13](tag:srg)
    [- 3.13.7](tag:dt)
    [- AMQP-0-9-1](tag:hws,hws_hk,hws_eu)
  Monthly.[N].values.[N].detail.[N].storage
    string    **参数解释**：
    消息存储空间。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].product_id
    string    **参数解释**：
    产品ID。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].spec_code
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].io.[N].io_type
    string    **参数解释**：
    IO类型。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    **参数解释**：
    IO规格。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    **参数解释**：
    IO未售罄的可用区列表。
  Monthly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    IO已售罄的不可用区列表。
  Monthly.[N].values.[N].detail.[N].io.[N].volume_type
    string    **参数解释**：
    磁盘类型。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].ecs_flavor_id
    string    **参数解释**：
    该产品规格对应的虚拟机规格。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].arch_type
    string    **参数解释**：
    实例规格架构类型。当前仅支持X86。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].name
    string    **参数解释**：
    名称。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
