# ListProducts

在创建kafka实例时，需要配置订购的产品ID（即product_id），可通过该接口查询产品规格。

例如，要订购按需计费、基准带宽为100MB的kafka实例，可从接口响应消息中，查找Hourly的消息体，然后找到bandwidth为100MB的记录对应的product_id，该product_id的值即是创建上述kafka实例时需要配置的产品ID。

同时，unavailable_zones字段表示资源不足的可用区列表，如果为空，则表示所有可用区都有资源，如果不为空，则表示字段值的可用区没有资源。所以必须确保您购买的资源所在的可用区有资源，不在该字段列表内。

[例如，响应消息中bandwidth字段为1200MB的记录，unavailable_zones字段包含cn-east-2b、cn-east-2a和cn-east-2d，表示在华东-上海2的可用区1、可用区2、可用区3都没有该资源。](tag:hws)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --engine
    required    string    query    **参数解释**：
    消息引擎的类型。当前只支持kafka类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    kafka
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ListProducts --cli-profile=profileName --engine=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  Hourly.[N].name
    string    **参数解释**：
    消息引擎的名称，该字段显示为kafka。
    **取值范围**：
    不涉及。
  Hourly.[N].version
    string    **参数解释**：
    消息引擎的版本。
    **取值范围**：
    - 1.1.0。
    - 2.3.0。
    - 2.7。
  Hourly.[N].values.[N].detail.[N].tps
    string    **参数解释**：
    单位时间内的消息量最大值。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].storage
    string    **参数解释**：
    消息存储空间。
    **取值范围**：
    不涉及。
  Hourly.[N].values.[N].detail.[N].partition_num
    string    **参数解释**：
    Kafka实例的分区数量。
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
  Hourly.[N].values.[N].detail.[N].bandwidth
    string    **参数解释**：
    Kafka实例的基准带宽。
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
    - 1.1.0
    - 2.3.0
    - 2.7
  Monthly.[N].values.[N].detail.[N].tps
    string    **参数解释**：
    单位时间内的消息量最大值。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].storage
    string    **参数解释**：
    消息存储空间。
    **取值范围**：
    不涉及。
  Monthly.[N].values.[N].detail.[N].partition_num
    string    **参数解释**：
    Kafka实例的分区数量。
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
  Monthly.[N].values.[N].detail.[N].bandwidth
    string    **参数解释**：
    Kafka实例的基准带宽。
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
