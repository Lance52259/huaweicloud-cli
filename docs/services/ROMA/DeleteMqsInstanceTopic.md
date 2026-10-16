# DeleteMqsInstanceTopic

删除Topic。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --name
    required    string    query    待删除的topic，多个topic以“,”分割。
```

## 请求示例

```bash
hcloud ROMA DeleteMqsInstanceTopic --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].id
    string    Topic名称。
  topics.[N].success
    boolean    是否删除成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "id": "topic-mqs-test1",
      "success": true
    },
    {
      "id": "topic-mqs-test2",
      "success": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
