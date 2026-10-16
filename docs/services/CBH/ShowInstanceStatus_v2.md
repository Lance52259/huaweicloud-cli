# ShowInstanceStatus

获取堡垒机实例状态信息（未删除实例）。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/instance/{{server_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云堡垒机实例ID，使用UUID格式表示。
    
    获取方法详见用户指南里面的实例"查看实例详情"
```

## 请求示例

```bash
hcloud CBH ShowInstanceStatus/v2 --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    云堡垒机实例名称。
  status
    string    堡垒机实例状态。
    - POWERING_ON：正在开启
    - POWERING_OFF：正在关闭
    - DELETE_WAITE：等待删除
    - REBOOTING：重启中
    - RESIZE：变更中
    - UPGRADING：升级中
    - FROZEN：冻结
    - ACTIVE：运行
  server_id
    string    云堡垒机实例ID，使用UUID格式表示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "cbh-test",
  "server_id": "e113077b-xxxx-xxxx-xxxx-be60289cd258",
  "status": "POWERING_ON"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
