# ListSecurityReportSubscriptions

查询安全报告订阅列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/security-report/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。仅支持查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - all_granted_eps：所有企业项目
    
    **默认取值：**
    all_granted_eps
  --limit
    optional    integer    query    **参数解释：**
    分页查询的单页返回数量，控制每次请求返回的记录条数。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始位置，表示从第几条记录开始返回（从0开始计数）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --report_category
    optional    string    query    **参数解释：**
    报告类型
    **约束限制：**
    不涉及
    **取值范围：**
    - daily_report：安全日报
    - weekly_report：安全周报
    - monthly_report：安全月报
    - custom_report：自定义报告
    
    **默认取值：**
    不涉及
  --report_name
    optional    string    query    **参数解释：**
    报告模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    只能由中文、字母、数字和括号内所列符号（_-.:：）组成，且不能超过256个字符长度。
    **默认取值：**
    不涉及
  --report_status
    optional    string    query    **参数解释：**
    开启状态
    **约束限制：**
    不涉及
    **取值范围：**
    - opened：已开启
    - closed：已关闭
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListSecurityReportSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListSecurityReportSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "report_category": "value",
    "report_name": "value",
    "report_status": "value"
  }
}
```

```bash
hcloud WAF ListSecurityReportSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    安全报告订阅数
  items.[N].subscription_id
    string    **参数解释：**
    订阅ID
    **取值范围：**
    不涉及
  items.[N].report_id
    string    **参数解释：**
    报告ID
    **取值范围：**
    不涉及
  items.[N].report_name
    string    **参数解释：**
    报告模板名称
    **取值范围：**
    只能由中文、字母、数字和括号内所列符号（_-.:：）组成，且不能超过256个字符长度。
  items.[N].sending_period
    string    **参数解释：**
    发送时间段
    **取值范围：**
    - morning：00:00~06:00
    - noon：06:00~12:00
    - afternoon：12:00~18:00
    - evening：18:00~24:00
  items.[N].report_category
    string    **参数解释：**
    报告类型
    **取值范围：**
    - daily_report：安全日报
    - weekly_report：安全周报
    - monthly_report：安全月报
    - custom_report：自定义报告
  items.[N].report_status
    string    **参数解释：**
    开启状态
    **取值范围：**
    - opened：已开启
    - closed：已关闭
  items.[N].is_all_enterprise_project
    boolean    **参数解释：**
    是否是所有企业项目
    **取值范围：**
    - true：是所有企业项目
    - false：不是所有企业项目
  items.[N].enterprise_project_id
    string    **参数解释：**
    企业项目ID，当前报告统计的企业项目范围
    **取值范围：**
    不涉及
  items.[N].template_eps_id
    string    **参数解释：**
    报告所属项目，生成的报告所归属的企业项目
    **取值范围：**
    不涉及
  items.[N].is_report_created
    boolean    **参数解释：**
    报告生成状态
    **取值范围：**
    - true：已生成
    - false：暂未生成
  items.[N].latest_create_time
    integer    **参数解释：**
    报告生成时间
    **取值范围：**
    13位毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "enterprise_project_id": "all_granted_eps",
      "is_all_enterprise_project": true,
      "is_report_created": true,
      "latest_create_time": 1741197940369,
      "report_category": "monthly_report",
      "report_id": "76200fad90d84e19be8015f9e956fbe3",
      "report_name": "test",
      "report_status": "opened",
      "sending_period": "morning",
      "subscription_id": "25e9444bb9634aaca0d0258964d254b3",
      "template_eps_id": 0
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
