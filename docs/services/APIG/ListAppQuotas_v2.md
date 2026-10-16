# ListAppQuotas

获取凭据配额列表。支持根据名称模糊查询

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --name
    optional    string    query    凭据配额名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListAppQuotas/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListAppQuotas/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud APIG ListAppQuotas/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  quotas.[N].app_quota_id
    string    凭据配额编号
  quotas.[N].name
    string    配额名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3-255字符
  quotas.[N].call_limits
    integer    凭据配额的访问次数限制
  quotas.[N].time_unit
    string    限定时间单位：SECOND:秒、MINUTE:分、HOUR:时、DAY:天
  quotas.[N].time_interval
    integer    配额的限定时间值
  quotas.[N].remark
    string    参数说明和描述
  quotas.[N].reset_time
    string    首次配额重置时间点，不配置默认为首次调用时间计算
  quotas.[N].create_time
    string    创建时间
  quotas.[N].bound_app_num
    integer    配额策略已绑定应用数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "app_quota_id": "c900c5612dbe451bb43cbcc49cfaf2f3",
      "call_limits": 1000,
      "create_time": "2020-09-19T07:27:47Z",
      "name": "ClientQuota_demo",
      "reset_time": "2020-09-20 00:00:00 +0000 +0000",
      "time_interval": 1,
      "time_unit": "DAY"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
