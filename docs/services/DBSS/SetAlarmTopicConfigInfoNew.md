# SetAlarmTopicConfigInfoNew

设置实例告警配置

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/alarm/topic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --alarm_cpu
    required    integer    body    CPU告警阈值(%)
  --alarm_disk
    required    integer    body    磁盘告警阈值(%)
  --alarm_memory
    required    integer    body    内存告警阈值(%)
  --alarm_num
    required    integer    body    每天发送告警总条数
  --alarm_switch
    required    string    body    通知开关
    - ON：开启 
    - OFF：关闭
  --alarm_risk.[N]
    optional    array<string>    body    告警等级,默认为空。
    - high：高 
    - medium：中 
    - low：低
  --alarm_topic_urn
    optional    string    body    通知消息主题URN,调用SMN服务接口获取。当alarm_switch为ON时必填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS SetAlarmTopicConfigInfoNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SetAlarmTopicConfigInfoNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_cpu": 80,
    "alarm_disk": 80,
    "alarm_memory": 80,
    "alarm_num": 10,
    "alarm_risk": [
      {}
    ],
    "alarm_switch": "string",
    "alarm_topic_urn": "urn:smn:cn-north-7:b9351f98c724428xxxxxxxxx:DBSS-Message"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS SetAlarmTopicConfigInfoNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态 
    - success：成功 
    - fail：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
