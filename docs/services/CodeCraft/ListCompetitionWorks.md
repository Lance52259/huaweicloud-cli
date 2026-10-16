# ListCompetitionWorks

第三方服务获取某个大赛某个阶段中一段时间内提交的作品信息。其中以请求参数read_time作为结束时间，定义向前一天或一小时内的时间作为查询范围

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`GET /v5/competitions/works`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --competition_id
    required    integer    query    要查询的大赛ID，由大赛平台提供
  --read_time
    required    string    query    查询的截止时间
  --stage_id
    required    integer    query    要查询的大赛阶段ID，由大赛平台提供
  --limit
    optional    integer    query    每页包含的作品记录数,如果不传默认返回100条，并且返回最大条数为100
  --offset
    optional    integer    query    作品记录的起始编号,如果不传默认从0开始,offset为0时表示从第一条记录开始
  --sort_dir
    optional    string    query    排序类型，支持asc|desc，默认为asc升序
  --sort_key
    optional    string    query    需要排序的字段，只支持works_id字段,如果不传则不进行排序
  --time_unit
    optional    string    query    查询的时间范围。day表示以read_time作为结束时间,前一天内作为查询范围,hour表示以read_time作为结束时间,前一小内时作为查询范围。
```

## 请求示例

1. 执行 `hcloud CodeCraft ListCompetitionWorks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeCraft ListCompetitionWorks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "competition_id": 1,
    "limit": 1,
    "offset": 1,
    "read_time": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "stage_id": 1,
    "time_unit": "value"
  }
}
```

```bash
hcloud CodeCraft ListCompetitionWorks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  works.[N].works_id
    string    作品ID
  works.[N].domain_id
    string    租户ID
  works.[N].team_id
    string    团队ID
  total
    integer    作品总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"works\": [\n    {\n      \"works_id\": \"4056012\",                                 //说明：作品ID\n      \"domain_id\": \"8624ae47cdc646e49e3fed2562c876e4\",       //说明：大赛ID\n      \"team_id\": \"2288803\"                                   //说明：团队ID\n    }\n  ],\n  \"total\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.0005",
  "error_msg": "该时间段没有可判题的作品"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CC.0001",
  "error_msg": "用户无权操作"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
