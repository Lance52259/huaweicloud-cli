# StartTask

该接口用于启动服务作业

- 云服务：VAS（VAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/{{service_name}}/tasks/{{task_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务名称
  --task_id
    required    string    path    指定的服务作业ID
```

## 请求示例

```bash
hcloud VAS StartTask --cli-profile=profileName --project_id=value --service_name=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0004",
  "error_msg": "The request param is invalid. parameter [task_id] does not match ^[0-9a-f]{32}|task\\w{8}$."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IVA.0005",
  "error_msg": "The requested resource is NOT found. Service face-detect not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
