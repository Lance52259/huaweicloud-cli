# ListAuditSummaryInfos

查询审计汇总信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/summary/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于10000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
```

## 请求示例

```bash
hcloud DBSS ListAuditSummaryInfos --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID
  audit_duration
    integer    审计总时长
  total_sql
    integer    语句总量
  total_risk
    integer    风险总量
  today_sql
    integer    今日语句
  today_risk
    integer    今日风险
  today_session
    integer    今日会话
  update_time
    integer    更新时间
  data_list.[N].id
    integer    ID
  data_list.[N].status
    string    状态
    - 1：success
    - 2：failure
  data_list.[N].project_id
    string    项目ID
  data_list.[N].instance_id
    integer    实例ID
  data_list.[N].instance_name
    string    实例名称
  data_list.[N].audit_duration
    integer    审计时长
  data_list.[N].total_sql
    integer    语句总量
  data_list.[N].total_risk
    integer    风险总量
  data_list.[N].today_sql
    integer    今日语句
  data_list.[N].today_risk
    integer    今日风险
  data_list.[N].today_session
    integer    今日会话
  data_list.[N].update_time
    integer    更新时间
  data_list.[N].reserve1
    string    保留字1
  data_list.[N].reserve2
    string    保留字2
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_duration": 99423,
  "data_list": [
    {
      "audit_duration": 99423,
      "id": 235049,
      "instance_id": 5542,
      "instance_name": "DBSS-mysql8-test",
      "project_id": "b9351f98c724428794ba7d105fa3558d",
      "reserve1": null,
      "reserve2": null,
      "status": "1",
      "today_risk": 0,
      "today_session": 0,
      "today_sql": 0,
      "total_risk": 380,
      "total_sql": 3537,
      "update_time": 1712570404093
    },
    {
      "audit_duration": 0,
      "id": 235050,
      "instance_id": 5550,
      "instance_name": "DBSS-Q1-test",
      "project_id": "b9351f98c724428794ba7d105fa3558d",
      "reserve1": null,
      "reserve2": null,
      "status": "1",
      "today_risk": 0,
      "today_session": 0,
      "today_sql": 0,
      "total_risk": 36,
      "total_sql": 148,
      "update_time": 1712570404138
    }
  ],
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "today_risk": 4354,
  "today_session": 4350,
  "today_sql": 4354,
  "total": 2,
  "total_risk": 1597508,
  "total_sql": 120267839,
  "update_time": 1712570404644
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
