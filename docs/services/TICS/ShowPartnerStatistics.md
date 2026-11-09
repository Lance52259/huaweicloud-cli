# ShowPartnerStatistics

功能描述：用户可以使用该接口进行联盟合作方统计。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/partners-statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --end_date
    optional    string    query    结束日期
  --start_date
    optional    string    query    开始日期
```

## 请求示例

```bash
hcloud TICS ShowPartnerStatistics --cli-profile=profileName --project_id=value --league_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].partner_access_cnt
    integer    合作方访问次数
  [N].partner_domain_alias
    string    租户别名
  [N].partner_domain_name
    string    租户名
  [N].partner_job_cnt
    integer    作业总数
  [N].partner_job_ins_cnt
    integer    实例总数
  [N].partner_job_ins_fail_cnt
    integer    实例失败数
  [N].partner_job_ins_intercept_cnt
    integer    实例拦截数
  [N].partner_job_ins_success_cnt
    integer    实例成功数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "partner_access_cnt": 193,
    "partner_domain_alias": "dayu002",
    "partner_domain_name": "user1",
    "partner_job_cnt": 0,
    "partner_job_ins_cnt": 3,
    "partner_job_ins_fail_cnt": 0,
    "partner_job_ins_intercept_cnt": 0,
    "partner_job_ins_success_cnt": 3
  },
  {
    "partner_access_cnt": 230,
    "partner_domain_alias": "league_creator",
    "partner_domain_name": "user2",
    "partner_job_cnt": 3,
    "partner_job_ins_cnt": 229,
    "partner_job_ins_fail_cnt": 23,
    "partner_job_ins_intercept_cnt": 0,
    "partner_job_ins_success_cnt": 206
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
