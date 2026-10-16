# ListTenantResourceStatistics

通过资源租户ID查询租户的资源统计信息。该接口仅为SC 6.0.x 提供，不建议其他用户使用。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/allocate-statistics/{{dimension-name}}/{{dimension-id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dimension-id
    required    string    path    查询统计数据指定维度的ID。
  --dimension-name
    required    string    path    查询统计数据的维度，目前仅支持"vdc"。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListTenantResourceStatistics --cli-profile=profileName --dimension-id=value --dimension-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objList": [
    {
      "azones": [
        {
          "allocatedDisk": [
            {
              "size": 3,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 4,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 1,
          "allocatedMemory": 3,
          "allocatedVcpu": 2,
          "azoneId": "azone01",
          "azoneName": "azone01"
        },
        {
          "allocatedDisk": [
            {
              "size": 2,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 1,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 4,
          "allocatedMemory": 6,
          "allocatedVcpu": 5,
          "azoneId": "azone02",
          "azoneName": "azone02"
        }
      ],
      "regionId": "region01",
      "regionName": "region01"
    },
    {
      "azones": [
        {
          "allocatedDisk": [
            {
              "size": 3,
              "volumeTypeId": "volumeType01",
              "volumeTypeName": "volumeType01"
            },
            {
              "size": 4,
              "volumeTypeId": "volumeType02",
              "volumeTypeName": "volumeType02"
            }
          ],
          "allocatedEcs": 32,
          "allocatedMemory": 32,
          "allocatedVcpu": 32,
          "azoneId": "azone02",
          "azoneName": "azone02"
        }
      ],
      "regionId": "region02",
      "regionName": "region02"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
