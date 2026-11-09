# CreateChannel

创建自定义事件通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/channels`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    创建通道时所使用的企业项目id
  --name
    required    string    body    通道名称，租户下唯一，由字母，数字，点，下划线和中划线组成，必须字母或数字开头，不能是default
  --cross_account
    optional    boolean    body    跨账号开关
  --description
    optional    string    body    通道描述
  --enterprise_project_id
    optional    string    body    企业项目id
  --policy.{*}.Action
    optional    string    body    固定值：eg:channels:putEvents
  --policy.{*}.Effect
    optional    string    body    固定值：Allow
  --policy.{*}.Principal.{*}.IAM.[N]
    optional    array<string>    body    -
  --policy.{*}.Resource
    optional    string    body    固定格式：urn:eg:cn-east-2:{project_id}:channel:{channel_name}
  --policy.{*}.Sid
    optional    string    body    固定值：allow_account_to_put_events
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateChannel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cross_account": true,
    "description": "first channel",
    "enterprise_project_id": "string",
    "name": "channel",
    "policy": {
      "{*}": {
        "Action": "string",
        "Effect": "string",
        "Principal": {
          "{*}": {
            "IAM": [
              {}
            ]
          }
        },
        "Resource": "string",
        "Sid": "string"
      }
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    通道ID
  name
    string    通道名称
  description
    string    通道描述
  provider_type
    string    通道提供方类型，OFFICIAL：官方事件通道；CUSTOM：自定义事件通道；PARTNER：伙伴事件通道
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
  enterprise_project_id
    string    企业项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-12-09 09:00:00",
  "description": "first channel",
  "enterprise_project_id": "string",
  "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
  "name": "channel",
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
