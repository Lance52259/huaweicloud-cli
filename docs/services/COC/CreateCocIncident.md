# CreateCocIncident

CreateExternalIncident 创建事件单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/incident/create`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --creator
    required    string    body    创单人
  --incident_level
    required    string    body    事件级别
    参考：枚举 事件级别incident_level
  --incident_source
    required    string    body    单据来源
    参考：枚举 事件来源incident_source
  --incident_title
    required    string    body    事件标题，最大长度：200
  --incident_type
    required    string    body    事件类别
    参考：枚举 事件类别incident_type
  --is_service_interrupt
    required    string    body    业务是否中断，取值：true/false
  --assignee_role
    optional    string    body    排班角色，排班场景和责任人不能同时为空
  --assignee_scene
    optional    string    body    排班场景，责任人和排班角色不能同时为空
  --current_cloud_service.[N]
    optional    array<string>    body    归属应用ID，现在只支持1个
  --enterprise_project.[N]
    optional    array<string>    body    企业项目ID，现在只支持1个
  --incident_assignee.[N]
    optional    array<string>    body    责任人，排班场景和排班角色不能同时为空，现在只支持1个
  --incident_description
    optional    string    body    事件描述，最大长度：600
  --incident_ownership
    optional    string    body    事件归属
  --region.[N]
    optional    array<string>    body    区域Code，如果自动拉起WarRoom则为必填，现在只支持1个
  --start_time
    optional    integer    body    故障发生时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateCocIncident --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateCocIncident --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assignee_role": "5c98daa7eb014a78a14919089678310b",
    "assignee_scene": "5c98daa7eb014a78a14919089678310b",
    "creator": "25819b46251b46218bf6ad238ddd860c",
    "current_cloud_service": [
      {}
    ],
    "enterprise_project": [
      {}
    ],
    "incident_assignee": [
      {}
    ],
    "incident_description": "事件描述",
    "incident_level": "level_10",
    "incident_ownership": "incident_ownership_300",
    "incident_source": "incident_source_manual",
    "incident_title": "事件标题",
    "incident_type": "inc_type_p_security_issues",
    "is_service_interrupt": true,
    "region": [
      {}
    ],
    "start_time": "1751873060000"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateCocIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.incident_num
    string    事件单号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "incident_num": "IM202401121015200199403234"
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
