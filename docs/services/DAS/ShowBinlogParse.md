# ShowBinlogParse

查看binlog概览

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/show`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --file_name
    required    string    body    binlog文件名称
  --cur_page
    optional    integer    body    页码
  --per_page
    optional    integer    body    每页记录数
```

## 请求示例

1. 执行 `hcloud DAS ShowBinlogParse --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowBinlogParse --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cur_page": 1,
    "file_name": "value",
    "per_page": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_list.[N].log_name
    string    文件名称
  event_list.[N].pos
    integer    位置
  event_list.[N].event_type
    string    事件类型
  event_list.[N].server_id
    string    服务器ID
  event_list.[N].end_log_pos
    integer    结束位置
  event_list.[N].info
    string    信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
