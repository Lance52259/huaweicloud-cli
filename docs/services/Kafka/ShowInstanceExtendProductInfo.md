# ShowInstanceExtendProductInfo

查询实例的扩容规格列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --engine
    required    string    query    消息引擎的类型。当前支持的类型为kafka。
  --type
    required    string    query    [产品的类型。
    - advanced: 专享版
    - platinum: 铂金版
    - dec: 专属云版
    - exp: 体验版](tag:hws,hws_hk,ctc,sbc,hk_sbc,cmcc,hws_eu)
```

## 请求示例

```bash
hcloud Kafka ShowInstanceExtendProductInfo --cli-profile=profileName --project_id=value --instance_id=value --engine=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hourly.[N].name
    string    消息引擎的名称，该字段显示为kafka。
  hourly.[N].version
    string    消息引擎的版本，当前支持1.1.0、2.3.0和2.7。
  hourly.[N].values.[N].detail.[N].tps
    string    单位时间内的消息量最大值。
  hourly.[N].values.[N].detail.[N].storage
    string    消息存储空间。
  hourly.[N].values.[N].detail.[N].partition_num
    string    Kafka实例的分区数量。
  hourly.[N].values.[N].detail.[N].product_id
    string    产品ID。
  hourly.[N].values.[N].detail.[N].spec_code
    string    规格ID。
  hourly.[N].values.[N].detail.[N].io.[N].io_type
    string    IO类型。
  hourly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    IO规格。
  hourly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    IO未售罄的可用区列表。
  hourly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    IO已售罄的不可用区列表。
  hourly.[N].values.[N].detail.[N].io.[N].volume_type
    string    磁盘类型。
  hourly.[N].values.[N].detail.[N].bandwidth
    string    Kafka实例的基准带宽。
  hourly.[N].values.[N].detail.[N].recommend_max_consGroups
    string    Kafka实例最大消费组数参考值。
  hourly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    可用区编码。
  hourly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    可用区编码。
  hourly.[N].values.[N].detail.[N].ecs_flavor_id
    string    该产品规格对应的虚拟机规格。
  hourly.[N].values.[N].detail.[N].arch_type
    string    实例规格架构类型。当前仅支持X86。
  hourly.[N].values.[N].name
    string    实例类型。
  hourly.[N].values.[N].unavailable_zones.[N]
    array<string>    可用区编码。
  hourly.[N].values.[N].available_zones.[N]
    array<string>    可用区编码。
  monthly.[N].name
    string    消息引擎的名称，该字段显示为kafka。
  monthly.[N].version
    string    消息引擎的版本，当前支持1.1.0、2.3.0和2.7。
  monthly.[N].values.[N].detail.[N].tps
    string    单位时间内的消息量最大值。
  monthly.[N].values.[N].detail.[N].storage
    string    消息存储空间。
  monthly.[N].values.[N].detail.[N].partition_num
    string    Kafka实例的分区数量。
  monthly.[N].values.[N].detail.[N].product_id
    string    产品ID。
  monthly.[N].values.[N].detail.[N].spec_code
    string    规格ID。
  monthly.[N].values.[N].detail.[N].io.[N].io_type
    string    IO类型。
  monthly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    IO规格。
  monthly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    IO未售罄的可用区列表。
  monthly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    IO已售罄的不可用区列表。
  monthly.[N].values.[N].detail.[N].io.[N].volume_type
    string    磁盘类型。
  monthly.[N].values.[N].detail.[N].bandwidth
    string    Kafka实例的基准带宽。
  monthly.[N].values.[N].detail.[N].recommend_max_consGroups
    string    Kafka实例最大消费组数参考值。
  monthly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    可用区编码。
  monthly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    可用区编码。
  monthly.[N].values.[N].detail.[N].ecs_flavor_id
    string    该产品规格对应的虚拟机规格。
  monthly.[N].values.[N].detail.[N].arch_type
    string    实例规格架构类型。当前仅支持X86。
  monthly.[N].values.[N].name
    string    实例类型。
  monthly.[N].values.[N].unavailable_zones.[N]
    array<string>    可用区编码。
  monthly.[N].values.[N].available_zones.[N]
    array<string>    可用区编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
