# ListDdlLogs

查询指定实例的DDL下载日志列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ddl-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    租户在某一project下的实例ID
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    integer    query    **参数解释**：
    
    查询结束时间。格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    query    **参数解释**：
    
    实例下的节点ID
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --start_time
    required    integer    query    **参数解释**：
    
    查询开始时间。格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    每页显示条数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-100
    
    **默认取值**：
    
    10
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0
    
    **默认取值**：
    
    0
```

## 请求示例

1. 执行 `hcloud GaussDB ListDdlLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListDdlLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud GaussDB ListDdlLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ddl_logs.[N].id
    string    **参数解释**：
    
    日志文件ID。
    
    **取值范围**：
    
    不涉及。
  ddl_logs.[N].file_name
    string    **参数解释**：
    
    日志文件名称。
    
    **取值范围**：
    
    不涉及。
  ddl_logs.[N].file_size
    integer    **参数解释**：
    
    日志文件大小，单位为字节。
    
    **取值范围**：
    
    不涉及。
  ddl_logs.[N].create_time
    string    **参数解释**：
    
    日志文件上传的创建时间。
    
    **取值范围**：
    
    不涉及。
  ddl_logs.[N].end_time
    string    **参数解释**：
    
    日志文件上传的结束时间。
    
    **取值范围**：
    
    不涉及。
  ddl_logs.[N].status
    string    **参数解释**：
    
    日志文件的状态。
    
    **取值范围**：
    
    - Active：表示正常。
    - Disable：表示不可用。
  total_count
    integer    **参数解释**：
    
    总条数。
    
    **取值范围**：
    
    不涉及。
  keep_days
    integer    **参数解释**：
    
    日志保留天数。
    
    **取值范围**：
    
    不涉及。
  switch_status
    string    **参数解释**：
    
    DDL日志下载开关状态。
    
    **取值范围**：
    
    - ON，开启。
    - OFF，关闭。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_files": [
    {
      "create_time": "2026-03-25 12:00:00",
      "end_time": "2026-03-25 13:00:00",
      "file_name": "20260325190036_OmaLog",
      "file_size": 1024000,
      "id": "a193e8a9f1cdt49d886153ced55b5b661br07",
      "stauts": "Active"
    },
    {
      "create_time": "2026-03-25 06:59:34",
      "end_time": "2026-03-25 07:59:29",
      "file_name": "20260325150000_OmaLog",
      "file_size": 1844832,
      "id": "3f18b461f8a8t4a4539b2a76151bbb0b0br07",
      "stauts": "Active"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
