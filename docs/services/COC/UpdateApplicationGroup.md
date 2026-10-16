# UpdateApplicationGroup

修改分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/groups/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    分组ID。
  --name
    required    string    body    分组名称。
  --sync_mode
    required    string    body    资源关联方式，MANUAL表示手动，AUTO表示智能。
  --relation_configurations.[N].parameters.{*}
    optional    string    body    配置参数。
  --relation_configurations.[N].type
    optional    string    body    配置类型。
  --sync_rules.[N].ep_id
    optional    string    body    企业项目id。
  --sync_rules.[N].rule_tags
    optional    string    body    关联标签。
```

## 请求示例

1. 执行 `hcloud COC UpdateApplicationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateApplicationGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "value"
      }
    ],
    "sync_mode": "value",
    "sync_rules": [
      {
        "ep_id": "value",
        "rule_tags": "value"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    分组id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "68511cc08ddf0b61cf6f5b36"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
