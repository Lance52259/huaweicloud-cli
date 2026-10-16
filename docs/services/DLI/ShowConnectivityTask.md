# ShowConnectivityTask

该API用于在连通性测试提交后查询连通性结果。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/queues/{{queue_name}}/connection-test/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    -
  --task_id
    required    string    path    -
```

## 请求示例

```bash
hcloud DLI ShowConnectivityTask --cli-profile=profileName --project_id=value --queue_name=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connectivity
    string    连通性测试结果
  is_success
    boolean    请求发送是否成功。“true”表示请求发送成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connectivity": "REACHABLE",
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
