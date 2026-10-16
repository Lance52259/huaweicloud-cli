# ListInstanceOperations

查询实例是否可以扩容

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/operations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --operation
    required    string    query    操作信息。
```

## 请求示例

```bash
hcloud DCS ListInstanceOperations --cli-profile=profileName --project_id=value --instance_id=value --operation=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  operations.[N].operation
    string    操作信息
  operations.[N].is_support
    boolean    是否支持该操作
  operations.[N].cause_id
    string    不支持该操作的原因ID，仅在is_support为false时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "dacf949d-7f8a-4244-a4e8-6a4119186ac3",
  "operations": [
    {
      "cause_id": null,
      "is_support": true,
      "operation": "extend"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
