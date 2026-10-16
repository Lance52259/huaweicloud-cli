# DeleteDataFilterRules

删除数据过滤规则信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/jobs/{{job_id}}/filter-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    数据迁移任务ID，用于指定要删除过滤规则的目标任务。
  --rule_ids.[N]
    required    array<integer>    body    待删除的数据过滤规则ID列表，支持批量删除多个规则。对应查询接口响应中的`batch_id`字段。
  --type
    required    string    body    数据过滤条件类型，指定要删除的过滤规则所属的配置层级，取值common表示一般过滤条件，config表示高级配置过滤条件
```

## 请求示例

1. 执行 `hcloud DRS DeleteDataFilterRules/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS DeleteDataFilterRules/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "rule_ids": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS DeleteDataFilterRules/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
