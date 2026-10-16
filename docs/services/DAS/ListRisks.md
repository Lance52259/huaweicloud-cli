# ListRisks

查询风险列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tenant-panel/query-risk-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    query    数据库类型
  --from
    required    integer    query    开始时间（Unix timestamp，毫秒）
  --to
    required    integer    query    结束时间（Unix timestamp，毫秒）
  --metric_code
    optional    string    query    指标码
  --num
    optional    integer    query    返回TOP风险实例数量
```

## 请求示例

1. 执行 `hcloud DAS ListRisks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListRisks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": "value",
    "from": 1,
    "metric_code": "value",
    "num": 1,
    "to": 1
  }
}
```

```bash
hcloud DAS ListRisks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_code
    string    指标名
  display_metric_codes.[N]
    array<string>    指标展示名称
  metric_names.[N]
    array<string>    指标名称
  units.[N]
    array<string>    单位
  items.[N].node_id
    string    节点ID
  items.[N].instance_info.instance_id
    string    实例ID
  items.[N].instance_info.instance_name
    string    实例名称
  items.[N].values.[N]
    array<number>    指标值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
