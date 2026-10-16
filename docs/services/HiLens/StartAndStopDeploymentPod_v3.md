# StartAndStopDeploymentPod

启动/停止部署下的指定实例。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/deployments/{{deployment_id}}/{{pod_id}}/action/{{action}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    path    操作请求，分别为，pause停止，resume启动
  --deployment_id
    required    string    path    部署ID，可以在部署详情中获取指定ID
  --pod_id
    required    string    path    节点ID, 可以在部署详情中获取指定ID
```

## 请求示例

```bash
hcloud HiLens StartAndStopDeploymentPod/v3 --cli-profile=profileName --project_id=value --action=value --deployment_id=value --pod_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pod_id
    string    pod的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pod_id": "12312433235465654777"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
