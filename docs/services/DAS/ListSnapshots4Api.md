# ListSnapshots4Api

查询快照

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --cur_page
    optional    integer    query    当前页码
  --end_at
    optional    integer    query    结束时间（Unix时间戳，毫秒）
  --module
    optional    integer    query    模块
  --per_page
    optional    integer    query    每页记录数
  --start_at
    optional    integer    query    开始时间（Unix时间戳，毫秒）
```

## 请求示例

1. 执行 `hcloud DAS ListSnapshots4Api --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSnapshots4Api --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_at": 1,
    "module": 1,
    "per_page": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListSnapshots4Api --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    integer    快照ID
  items.[N].status
    integer    快照状态。取值范围：0（等待中）、1（运行中）、2（失败）、3（成功）
  items.[N].create_at
    integer    锁快照创建时间
  items.[N].find_lock
    integer    是否找到有锁。取值范围：0（否）、1（是）
  count
    integer    快照总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
