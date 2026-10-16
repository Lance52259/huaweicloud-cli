# ListTableHistograms

检索表直方图

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/histograms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
  --query
    required    string    body    检索查询条件, 语法介绍请参考帮助文档。
  --from
    optional    integer    body    毫秒时间戳
  --to
    optional    integer    body    毫秒时间戳
```

## 请求示例

1. 执行 `hcloud SecMaster ListTableHistograms/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListTableHistograms/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "from": 1,
    "query": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "table_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListTableHistograms/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  histograms.[N].count
    integer    总数
  histograms.[N].from
    integer    毫秒时间戳
  histograms.[N].to
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histograms": [
    {
      "count": 0,
      "from": 1768459180000,
      "to": 1768459200000
    },
    {
      "count": 0,
      "from": 1768459200000,
      "to": 1768459220000
    },
    {
      "count": 0,
      "from": 1768459220000,
      "to": 1768459240000
    },
    {
      "count": 0,
      "from": 1768459240000,
      "to": 1768459260000
    },
    {
      "count": 0,
      "from": 1768459260000,
      "to": 1768459280000
    },
    {
      "count": 0,
      "from": 1768459280000,
      "to": 1768459300000
    },
    {
      "count": 0,
      "from": 1768459300000,
      "to": 1768459320000
    },
    {
      "count": 0,
      "from": 1768459320000,
      "to": 1768459340000
    },
    {
      "count": 0,
      "from": 1768459340000,
      "to": 1768459360000
    },
    {
      "count": 0,
      "from": 1768459360000,
      "to": 1768459380000
    },
    {
      "count": 0,
      "from": 1768459380000,
      "to": 1768459400000
    },
    {
      "count": 0,
      "from": 1768459400000,
      "to": 1768459420000
    },
    {
      "count": 0,
      "from": 1768459420000,
      "to": 1768459440000
    },
    {
      "count": 0,
      "from": 1768459440000,
      "to": 1768459460000
    },
    {
      "count": 0,
      "from": 1768459460000,
      "to": 1768459480000
    },
    {
      "count": 0,
      "from": 1768459480000,
      "to": 1768459500000
    },
    {
      "count": 0,
      "from": 1768459500000,
      "to": 1768459520000
    },
    {
      "count": 0,
      "from": 1768459520000,
      "to": 1768459540000
    },
    {
      "count": 0,
      "from": 1768459540000,
      "to": 1768459560000
    },
    {
      "count": 0,
      "from": 1768459560000,
      "to": 1768459580000
    },
    {
      "count": 0,
      "from": 1768459580000,
      "to": 1768459600000
    },
    {
      "count": 0,
      "from": 1768459600000,
      "to": 1768459620000
    },
    {
      "count": 0,
      "from": 1768459620000,
      "to": 1768459640000
    },
    {
      "count": 0,
      "from": 1768459640000,
      "to": 1768459660000
    },
    {
      "count": 0,
      "from": 1768459660000,
      "to": 1768459680000
    },
    {
      "count": 0,
      "from": 1768459680000,
      "to": 1768459700000
    },
    {
      "count": 0,
      "from": 1768459700000,
      "to": 1768459720000
    },
    {
      "count": 0,
      "from": 1768459720000,
      "to": 1768459740000
    },
    {
      "count": 0,
      "from": 1768459740000,
      "to": 1768459760000
    },
    {
      "count": 0,
      "from": 1768459760000,
      "to": 1768459780000
    },
    {
      "count": 0,
      "from": 1768459780000,
      "to": 1768459800000
    },
    {
      "count": 0,
      "from": 1768459800000,
      "to": 1768459820000
    },
    {
      "count": 0,
      "from": 1768459820000,
      "to": 1768459840000
    },
    {
      "count": 0,
      "from": 1768459840000,
      "to": 1768459860000
    },
    {
      "count": 0,
      "from": 1768459860000,
      "to": 1768459880000
    },
    {
      "count": 0,
      "from": 1768459880000,
      "to": 1768459900000
    },
    {
      "count": 0,
      "from": 1768459900000,
      "to": 1768459920000
    },
    {
      "count": 0,
      "from": 1768459920000,
      "to": 1768459940000
    },
    {
      "count": 0,
      "from": 1768459940000,
      "to": 1768459960000
    },
    {
      "count": 0,
      "from": 1768459960000,
      "to": 1768459980000
    },
    {
      "count": 0,
      "from": 1768459980000,
      "to": 1768460000000
    },
    {
      "count": 0,
      "from": 1768460000000,
      "to": 1768460020000
    },
    {
      "count": 0,
      "from": 1768460020000,
      "to": 1768460040000
    },
    {
      "count": 0,
      "from": 1768460040000,
      "to": 1768460060000
    },
    {
      "count": 0,
      "from": 1768460060000,
      "to": 1768460080000
    },
    {
      "count": 0,
      "from": 1768460080000,
      "to": 1768460100000
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
