# ShowPartnerStatistics

功能描述：用户可以使用该接口进行联盟合作方统计。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/partners-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
