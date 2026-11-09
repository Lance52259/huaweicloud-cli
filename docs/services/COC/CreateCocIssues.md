# CreateCocIssues

CreateExternalIssues 创建问题单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/issues/create`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --description
    required    string    body    描述
  --impacted_cloud_services.[N]
    required    array<string>    body    影响应用ID，最多10条
  --level
    required    string    body    问题级别
    issues_level_1000 致命
    issues_level_2000 严重
    issues_level_3000 一般
  --reproduce_probability
    required    string    body    重现概率
    issues_reproduce_probability_1000 有条件必现
    issues_reproduce_probability_2000 有条件概率重现
    issues_reproduce_probability_3000 无规律重现
    issues_reproduce_probability_4000 很难重现
  --root_cause_cloud_service.[N]
    required    array<string>    body    责任应用ID，必填,限1条
  --ticket_type
    required    string    body    问题类型
    issues_type_1000  功能性问题
    issues_type_2000  性能问题
    issues_type_3000  可靠性问题
    issues_type_4000  兼容性问题
    issues_type_5000  用户体验问题
    issues_type_6000  可维护性问题
    issues_type_7000  变更类问题
    issues_type_8000  安全问题
    issues_type_9000  工程实施类
    issues_type_10000 交付部署问题
    issues_type_11000 LLD规划问题
    issues_type_12000 供用商问题
    issues_type_13000 咨询类问题
    issues_type_14000 需求类问题
    issues_type_15000 其他问题
  --title
    required    string    body    标题
  --virtual_schedule_type
    required    string    body    排班类型
    参考：枚举
    issues_mgmt_virtual_schedule_type_1000 排班,schedule_scenes排班场景,virtual_schedule_role排班角色必填,指定排班
    issues_mgmt_virtual_schedule_type_2000 个人,issue_contact_person字段必填,指定责任人
  --creator
    optional    string    body    创建人id
  --enterprise_project
    optional    string    body    企业项目id
  --fount_time
    optional    integer    body    发现时间
  --issue_contact_person
    optional    string    body    问题责任人id
  --regions.[N]
    optional    array<string>    body    区域Code,最大100个
  --schedule_scenes
    optional    string    body    排班场景id
  --source
    optional    string    body    问题来源
    issues_source_1000 事件
    issues_source_2000 Warroom
    issues_source_3000 告警
  --source_id
    optional    string    body    问题来源id
  --virtual_schedule_role
    optional    string    body    排班角色id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateCocIssues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateCocIssues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "creator": "647703203b1e250e0085152a",
    "description": "xxx problem",
    "enterprise_project": "647703203b1e250e0085152a",
    "fount_time": 1716968654000,
    "impacted_cloud_services": [
      {}
    ],
    "issue_contact_person": "647703203b1e250e0085152a",
    "level": "issues_level_3000",
    "regions": [
      {}
    ],
    "reproduce_probability": "issues_reproduce_probability_1000",
    "root_cause_cloud_service": [
      {}
    ],
    "schedule_scenes": "647703203b1e250e0085152a",
    "source": "issues_source_1000",
    "source_id": "647703203b1e250e0085152a",
    "ticket_type": "issues_type_1000",
    "title": "xxx problem",
    "virtual_schedule_role": "647703203b1e250e0085152a",
    "virtual_schedule_type": "issues_mgmt_virtual_schedule_type_2000"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateCocIssues --cli-profile=profileName --cli-jsonInput=request.json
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
  data.ticket_id
    string    问题单号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "ticket_id": "ISU20240528162217012349222"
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
