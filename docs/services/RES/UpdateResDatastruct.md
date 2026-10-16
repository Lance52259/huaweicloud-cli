# UpdateResDatastruct

修改数据源中的特征。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`PUT /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources/{{datasource_id}}/data-struct`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源id。
  --workspace_id
    required    string    path    工作空间id。
  --behaviors.negative_behaviors.[N].behavior_type
    optional    string    body    行为类型。
  --behaviors.negative_behaviors.[N].other_uses.[N]
    optional    array<string>    body    其他用途。
  --behaviors.negative_behaviors.[N].weight
    optional    integer    body    行为权重。
  --behaviors.positive_behaviors.[N].behavior_type
    optional    string    body    行为类型。
  --behaviors.positive_behaviors.[N].other_uses.[N]
    optional    array<string>    body    其他用途。
  --behaviors.positive_behaviors.[N].weight
    optional    integer    body    行为权重。
  --item_attrs.[N].data_type
    optional    string    body    数据类型。
  --item_attrs.[N].name
    optional    string    body    物品。
  --item_attrs.[N].other_uses.[N]
    optional    array<string>    body    其他用途。
  --user_attrs.[N].data_type
    optional    string    body    数据类型。
  --user_attrs.[N].name
    optional    string    body    用户名称。
```

## 请求示例

1. 执行 `hcloud RES UpdateResDatastruct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES UpdateResDatastruct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "behaviors": {
      "negative_behaviors": [
        {
          "behavior_type": "value",
          "other_uses": [
            {}
          ],
          "weight": 1
        }
      ],
      "positive_behaviors": [
        {
          "behavior_type": "value",
          "other_uses": [
            {}
          ],
          "weight": 1
        }
      ]
    },
    "item_attrs": [
      {
        "data_type": "value",
        "name": "value",
        "other_uses": [
          {}
        ]
      }
    ],
    "user_attrs": [
      {
        "data_type": "value",
        "name": "value"
      }
    ]
  },
  "path": {
    "datasource_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "X-Auth-Token": "value"
  }
}
```

```bash
hcloud RES UpdateResDatastruct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功
  message
    string    返回消息
  error_code
    string    错误码（请求成功时，不返回此字段）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "Successed to update data source."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
