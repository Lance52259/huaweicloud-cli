# DeleteDataFilterRules

删除数据过滤规则信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`DELETE /v5/{{project_id}}/jobs/{{job_id}}/filter-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DRS DeleteDataFilterRules/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS DeleteDataFilterRules/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rule_ids": [
      {}
    ],
    "type": "common"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS DeleteDataFilterRules/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
