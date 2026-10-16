# ShowDatasetStatistics

用户可以使用该接口进行联盟数据集统计。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/datasets-statistics`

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
hcloud TICS ShowDatasetStatistics --cli-profile=profileName --project_id=value --league_id=value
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
    "dataset_domain_alias": "dayu002",
    "dataset_domain_name": "user1",
    "dataset_id": "fc072100587a4d97b49e949aa0db15ea",
    "dataset_intercept_cnt": 0,
    "dataset_name": "autotest_tfdata2_zx_guest",
    "dataset_use_cnt": 108
  },
  {
    "dataset_domain_alias": "league_creator",
    "dataset_domain_name": "user2",
    "dataset_id": "98da677393984e9cb250cf16090bd085",
    "dataset_intercept_cnt": 0,
    "dataset_name": "autotest_tfdata_zx_host",
    "dataset_use_cnt": 107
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
