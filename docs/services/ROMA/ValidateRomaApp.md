# ValidateRomaApp

校验指定条件的应用是否存在

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/validate-apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --id
    optional    string    query    应用ID
  --key
    optional    string    query    应用key
  --name
    optional    string    query    应用名称，不支持模糊匹配
```

## 请求示例

1. 执行 `hcloud ROMA ValidateRomaApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ValidateRomaApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "key": "value",
    "name": "value"
  }
}
```

```bash
hcloud ROMA ValidateRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用ID
  name
    string    应用名称
    - 字符集：支持中文、英文字母、数字、中划线、下划线、点、空格和中英文圆括号
    - 约束：实例下唯一
  remark
    string    应用描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "name": "MyApp",
  "remark": ""
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
