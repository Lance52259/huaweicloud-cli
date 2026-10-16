# ValidateDbData

传入schema或table列表数据，返回存在的数据列表

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/{{database}}/validate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    cluster_id
  --database
    required    string    path    database
  --data.[N]
    required    array<string>    body    schema或者table列表。
  --type
    required    string    body    **参数解释**：
    类型。
    **取值范围**：
    - schema
    - table
```

## 请求示例

1. 执行 `hcloud DWS ValidateDbData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ValidateDbData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "database": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ValidateDbData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    校验总结果数。
    **默认取值**：
    不涉及。
  success
    integer    **参数解释**：
    校验成功结果数。
    **默认取值**：
    不涉及。
  failure
    integer    **参数解释**：
    校验失败结果数。
    **默认取值**：
    不涉及。
  type
    string    **参数解释**：
    校验数据类型。
    **默认取值**：
    schema、table
  data.[N]
    array<string>    **参数解释**：
    校验成功结果数据。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "public",
    "pk"
  ],
  "failure": 1,
  "success": 2,
  "total": 3,
  "type": "schema"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
