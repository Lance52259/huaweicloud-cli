# ListSqlInjectionRules

查询SQL注入规则策略

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/dbss/audit/rule/sql-injections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --page
    optional    integer    body    当前页
  --risk_levels
    optional    string    body    风险级别
    - HIGH：高
    - MEDIUM：中
    - LOW：低
    - NO_RISK：无风险
  --size
    optional    integer    body    每页大小
```

## 请求示例

1. 执行 `hcloud DBSS ListSqlInjectionRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListSqlInjectionRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "page": 1,
    "risk_levels": "value",
    "size": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ListSqlInjectionRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    SQL规则ID
  rules.[N].name
    string    SQL规则名称
  rules.[N].status
    string    规则的状态：
    - ON：启用
    - OFF：禁用
  rules.[N].risk_level
    string    风险级别
    - HIGH：高
    - MEDIUM：中
    - LOW：低
  rules.[N].type
    string    风险类型
    - SYSTEM：系统 
    - CUSTOMIZE：自定义
  rules.[N].rank
    integer    优先级。数字越小优先级越高。
  rules.[N].feature
    string    SQL命令特征
  rules.[N].regex
    string    正则表达式
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "feature": "正则表达式",
      "id": "zX4W2ngBo47GiyUSBuNs",
      "name": "MYSQL报错型SQL注入",
      "rank": 1,
      "regex": "((.*)?(select)\\s+[0-9]+\\s+from\\s+\\(\\s*select\\s+count(.*)?(concat)\\s*(.*)?(from)\\s*(information_schema.tables)(.*)?(group)\\s+(by)(.*)?)",
      "risk_level": "HIGH",
      "status": "ON",
      "type": "SYSTEM"
    }
  ],
  "total": 1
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
