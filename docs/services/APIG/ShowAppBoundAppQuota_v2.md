# ShowAppBoundAppQuota

查询指定凭据关联的凭据配额。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/bound-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
```

## 请求示例

```bash
hcloud APIG ShowAppBoundAppQuota/v2 --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_quota_id
    string    凭据配额编号
  name
    string    配额名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3-255字符
  call_limits
    integer    凭据配额的访问次数限制
  time_unit
    string    限定时间单位：SECOND:秒、MINUTE:分、HOUR:时、DAY:天
  time_interval
    integer    配额的限定时间值
  remark
    string    参数说明和描述
  reset_time
    string    首次配额重置时间点，不配置默认为首次调用时间计算
  create_time
    string    创建时间
  bound_app_num
    integer    配额策略已绑定应用数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
  "bound_app_num": 0,
  "call_limits": 1000,
  "create_time": "2020-09-19T07:27:47Z",
  "name": "ClientQuota_demo",
  "remark": "remark",
  "reset_time": "2020-09-20 00:00:00 +0000 +0000",
  "time_interval": 1,
  "time_unit": "DAY"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3002",
  "error_msg": "App 98df09fb-d459-4cbf-83a7-2b55ca6f3d5d does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
