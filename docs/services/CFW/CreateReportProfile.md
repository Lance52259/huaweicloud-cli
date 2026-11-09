# CreateReportProfile

创建安全报告模板

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/report-profile`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --category
    required    string    body    **参数解释**：
    报告类型
    **约束限制**：
    不涉及
    **取值范围**：
    daily 日报
    weekly 周报
    custom 自定义报告
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    模板名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    描述信息
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --send_period
    optional    integer    body    **参数解释**：
    发送时间，日报和周报需要设置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --send_week_day
    optional    integer    body    **参数解释**：
    发送星期，周报需要设置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --statistic_period.end_time
    optional    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --statistic_period.start_time
    optional    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --status
    optional    integer    body    **参数解释**：
    启用状态
    **约束限制**：
    不涉及
    **取值范围**：
    0 关闭
    1 启用
    **默认取值**：
    不涉及
  --subscription_type
    optional    integer    body    **参数解释**：
    通知方式
    **约束限制**：
    不涉及
    **取值范围**：
    0 SMN通知方式
    1 不需要通知
    **默认取值**：
    不涉及
  --topic_urn
    optional    string    body    **参数解释**：
    通知群组
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW CreateReportProfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW CreateReportProfile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "daily",
    "description": "string",
    "name": "string",
    "send_period": 0,
    "send_week_day": 0,
    "statistic_period": {
      "end_time": 0,
      "start_time": 0
    },
    "status": 0,
    "subscription_type": 0,
    "topic_urn": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW CreateReportProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    模板ID
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    模板名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "f9116386-4ef9-40b5-bc2e-bdd7c17b3650",
    "name": "fgsd"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
