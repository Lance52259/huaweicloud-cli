# ListSearchHistograms

获取数据分布直方图

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/histograms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --dataspace_id
    required    string    body    数据空间ID
  --from
    required    integer    body    查询开始时间点
  --pipe_id
    required    string    body    数据管道ID
  --query
    required    string    body    查询语句
  --to
    required    integer    body    查询结束时间点
```

## 请求示例

1. 执行 `hcloud SecMaster ListSearchHistograms/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListSearchHistograms/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataspace_id": "value",
    "from": 1,
    "pipe_id": "value",
    "query": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ListSearchHistograms/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histograms.[N].count
    integer    当前时间段内的数据条数
  histograms.[N].from
    integer    开始时间点
  histograms.[N].to
    integer    结束时间点
  total_count
    integer    数据总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histograms": [
    {
      "count": 1,
      "from": 1584883694354,
      "to": 1584883694360
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
