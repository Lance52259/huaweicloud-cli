# ListLeagueDatasets

功能描述：用户可以使用该接口查询联盟已注册数据集列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/datasets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
  --dataset_name
    optional    string    query    数据集名称
  --partner_name
    optional    string    query    partner_name
```

## 请求示例

1. 执行 `hcloud TICS ListLeagueDatasets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListLeagueDatasets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "league_id": "value",
    "project_id": "value"
  },
  "query": {
    "dataset_name": "value",
    "limit": 1,
    "offset": 1,
    "partner_name": "value"
  }
}
```

```bash
hcloud TICS ListLeagueDatasets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "columnList": [
        {
          "column_name": "id",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "STRING",
          "fl_label_type": "UNIQUE_ID"
        },
        {
          "column_name": "0",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "feature_type": "CONTINUOUS",
          "fl_label_type": "FEATURE"
        },
        {
          "column_name": "1",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "feature_type": "DISCRETE",
          "fl_label_type": "FEATURE"
        },
        {
          "column_name": "2",
          "data_id": "22a1537969d442a8a29f6148cd3c9b9b",
          "data_type": "FLOAT",
          "fl_label_type": "LABEL"
        }
      ],
      "create_time": "2022-11-14T09:08:35.000+00:00",
      "data_type": "LOCAL_CSV",
      "description": "",
      "id": "22a1537969d442a8a29f6148cd3c9b9b",
      "name": "ccc",
      "partner_domain_name": "user2"
    }
  ],
  "total": 1
}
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
