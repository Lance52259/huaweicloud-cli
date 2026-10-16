# ShowDdsConnectionStat

DDS连接统计

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dds-connection-stat`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --cur_page
    optional    integer    query    -
  --node_id
    optional    string    query    -
  --per_page
    optional    integer    query    -
```

## 请求示例

1. 执行 `hcloud DAS ShowDdsConnectionStat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowDdsConnectionStat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "node_id": "value",
    "per_page": 1
  }
}
```

```bash
hcloud DAS ShowDdsConnectionStat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_connections
    integer    总连接数
  total_inner_connections
    integer    内部连接总数
  total_outer_connections
    integer    外部连接总数
  inner_connections.[N].client_ip
    string    客户端IP
  inner_connections.[N].count
    integer    连接数
  outer_connections.[N].client_ip
    string    客户端IP
  outer_connections.[N].count
    integer    连接数
  inner_connections_size
    integer    内部连接详情总数
  outer_connections_size
    integer    外部连接详情总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
