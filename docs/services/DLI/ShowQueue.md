# ShowQueue

该API用于列出该project下指定的队列详情。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/queues/{{queue_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    指定查询的队列名称。
```

## 请求示例

```bash
hcloud DLI ShowQueue --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charging_mode": 1,
  "create_time": 1559529407904,
  "cu_count": 16,
  "cu_scale_in_limit": "",
  "cu_scale_out_limit": "",
  "cu_spec": 16,
  "description": "test0",
  "enterprise_project_id": "0",
  "is_success": true,
  "message": "",
  "owner": "ei_dlics_c00228924",
  "queue_name": "carbon",
  "queue_type": "sql",
  "resource_id": "3fa02d0e-8a6a-4ad8-bc22-b1053a5124e6",
  "resource_mode": 0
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
