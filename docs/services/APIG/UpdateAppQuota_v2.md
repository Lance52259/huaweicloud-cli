# UpdateAppQuota

修改凭据配额

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas/{{app_quota_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_quota_id
    required    string    path    凭据配额编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --call_limits
    required    integer    body    凭据配额的访问次数限制
  --name
    required    string    body    配额名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头
  --time_interval
    required    integer    body    流控的限定时间值
  --time_unit
    required    string    body    限定时间单位：SECOND:秒、MINUTE:分、HOUR:时、DAY:天
  --remark
    optional    string    body    参数说明和描述。
    
    不支持<，>字符
  --reset_time
    optional    string    body    首次配额重置时间点，不配置默认为首次调用时间计算
```

## 请求示例

1. 执行 `hcloud APIG UpdateAppQuota/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateAppQuota/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "call_limits": 1,
    "name": "value",
    "remark": "value",
    "reset_time": "value",
    "time_interval": 1,
    "time_unit": "value"
  },
  "path": {
    "app_quota_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateAppQuota/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  "call_limits": 1000,
  "create_time": "2020-09-19T07:27:47Z",
  "name": "ClientQuota_demo",
  "reset_time": "2020-09-20 00:00:00",
  "time_interval": 1,
  "time_unit": "DAY"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3325",
  "error_msg": "The API quota name already exists"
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
  "error_code": "APIG.3093",
  "error_msg": "App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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
