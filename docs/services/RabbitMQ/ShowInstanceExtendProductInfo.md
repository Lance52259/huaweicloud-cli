# ShowInstanceExtendProductInfo

查询可扩容规格列表。

RabbtiMQ只支持只增加节点数的扩容方式。

- 云服务：RabbitMQ（RabbitMQ）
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
    required    string    query    消息引擎的类型。支持的类型为rabbitmq。
  --type
    required    string    query    产品的类型。
      - advanced：专享版
```

## 请求示例

```bash
hcloud RabbitMQ ShowInstanceExtendProductInfo --cli-profile=profileName --project_id=value --instance_id=value --engine=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hourly.[N].name
    string    消息引擎的名称，该字段显示为rabbitmq。
  hourly.[N].version
    string    消息引擎的版本，当前支持3.8.35。
  hourly.[N].values.[N].detail.[N].storage
    string    消息存储空间。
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
    string    消息引擎的名称，该字段显示为rabbitmq。
  monthly.[N].version
    string    消息引擎的版本，当前支持3.8.35。
  monthly.[N].values.[N].detail.[N].storage
    string    消息存储空间。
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
      "name": "string",
      "values": [
        {
          "available_zones": [
            "string"
          ],
          "detail": [
            {
              "arch_type": "string",
              "available_zones": [
                "string"
              ],
              "ecs_flavor_id": "string",
              "io": [
                {
                  "available_zones": [
                    "string"
                  ],
                  "io_type": "string",
                  "storage_spec_code": "string",
                  "unavailable_zones": [
                    "string"
                  ],
                  "volume_type": "string"
                }
              ],
              "product_id": "string",
              "spec_code": "string",
              "storage": "string",
              "unavailable_zones": [
                "string"
              ]
            }
          ],
          "name": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "version": "string"
    }
  ],
  "monthly": [
    {
      "name": "string",
      "values": [
        {
          "available_zones": [
            "string"
          ],
          "detail": [
            {
              "arch_type": "string",
              "available_zones": [
                "string"
              ],
              "ecs_flavor_id": "string",
              "io": [
                {
                  "available_zones": [
                    "string"
                  ],
                  "io_type": "string",
                  "storage_spec_code": "string",
                  "unavailable_zones": [
                    "string"
                  ],
                  "volume_type": "string"
                }
              ],
              "product_id": "string",
              "spec_code": "string",
              "storage": "string",
              "unavailable_zones": [
                "string"
              ]
            }
          ],
          "name": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
