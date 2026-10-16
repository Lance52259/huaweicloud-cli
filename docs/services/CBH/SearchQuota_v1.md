# SearchQuota

查询云堡垒机配额信息。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cbs/instance/quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CBH SearchQuota/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota
    integer    剩余可创建云堡垒机实例个数。
  eip_quota
    integer    弹性公网IP个数，返回默认值1。
  status_v6
    string    IPV6ECS资源状态信息，返回默认值null。
  status
    string    ECS资源状态信息，返回默认值null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eip_quota": 1,
  "quota": 0,
  "status": null,
  "status_v6": null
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
