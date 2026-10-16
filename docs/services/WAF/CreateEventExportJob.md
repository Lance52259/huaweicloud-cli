# CreateEventExportJob

下发自定义导出攻击事件的异步任务

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/event/job/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dump_columns.[N]
    required    array<string>    body    **参数解释：**
    需要导出的列名称，指定攻击事件日志中需要导出的字段（如时间、事件ID、攻击类型等）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --recent
    required    string    body    **参数解释：**
    查询日志的时间范围，如1week（1周）、1month（1个月）
    **约束限制：**
    不涉及
    **取值范围：**
    - yesterday
    - today
    - 3days
    - 1week
    - 1month
    
    **默认取值：**
    不涉及
  --actions.[N]
    optional    array<string>    body    **参数解释：**
    查询指定防护动作列表的日志，仅导出执行这些动作的攻击事件（如block-拦截、log-日志）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --attacks.[N]
    optional    array<string>    body    **参数解释：**
    查询指定攻击类型列表的日志，仅导出这些类型的攻击事件（如SQL注入、XSS等）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --hosts.[N]
    optional    array<string>    body    **参数解释：**
    查询指定host列表的日志，仅导出这些域名对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --ids.[N]
    optional    array<string>    body    **参数解释：**
    查询指定事件ID列表的日志，仅导出包含这些ID的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --instances.[N]
    optional    array<string>    body    **参数解释：**
    查询指定instance列表的日志，仅导出这些实例对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nactions.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含防护动作列表的日志，排除执行这些动作的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nattacks.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含攻击类型列表的日志，排除这些类型的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nids.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含事件ID列表的日志，排除这些ID对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nrules.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含命中的规则id列表的日志，排除命中这些规则的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nsips.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含源ip列表的日志，排除这些IP对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --nurls.[N]
    optional    array<string>    body    **参数解释：**
    查询不包含攻击的url链接列表的日志，排除这些URL对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N]
    optional    array<string>    body    **参数解释：**
    查询指定命中的规则id列表的日志，仅导出命中这些规则的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sip
    optional    string    body    **参数解释：**
    查询指定源ip(模糊查询)，导出包含该IP（模糊匹配）的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sips.[N]
    optional    array<string>    body    **参数解释：**
    查询指定源ip列表的日志，仅导出这些IP对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --url
    optional    string    body    **参数解释：**
    查询指定攻击的url(模糊查询)，导出包含该URL（模糊匹配）的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --urls.[N]
    optional    array<string>    body    **参数解释：**
    查询指定攻击的url链接列表的日志，仅导出这些URL对应的攻击事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF CreateEventExportJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateEventExportJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {}
    ],
    "attacks": [
      {}
    ],
    "dump_columns": [
      {}
    ],
    "hosts": [
      {}
    ],
    "ids": [
      {}
    ],
    "instances": [
      {}
    ],
    "nactions": [
      {}
    ],
    "nattacks": [
      {}
    ],
    "nids": [
      {}
    ],
    "nrules": [
      {}
    ],
    "nsips": [
      {}
    ],
    "nurls": [
      {}
    ],
    "recent": "value",
    "rules": [
      {}
    ],
    "sip": "value",
    "sips": [
      {}
    ],
    "url": "value",
    "urls": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WAF CreateEventExportJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释：**
    异步任务的状态，如RUNNING（运行中）、SUCCESS（成功）、FAILED（失败）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  message
    string    **参数解释：**
    异步任务的描述，说明当前任务的进展或结果
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  job_id
    string    **参数解释：**
    异步任务的ID，用于查询任务进度或结果的唯一标识
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f67a449d22634193a7edd4edb5b29ee5",
  "message": "Checking domain name configuration",
  "status": "RUNNING"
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
