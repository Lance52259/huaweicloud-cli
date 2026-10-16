# DownloadDdlLogs

获取指定实例的DDL日志文件下载链接。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/ddl-log/download`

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
    
    租户在某一project下的实例id
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字、下划线组成，且长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --log_ids.[N]
    required    array<string>    body    **参数解释**：
    
    DDL日志文件ID列表。
    
    **约束限制**：
    
    列表数量小于等于10。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB DownloadDdlLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB DownloadDdlLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "log_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB DownloadDdlLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  download_files.[N].id
    string    **参数解释**：
    
    日志文件ID。
    
    **取值范围**：
    
    不涉及。
  download_files.[N].file_name
    string    **参数解释**：
    
    日志文件名称。
    
    **取值范围**：
    
    不涉及。
  download_files.[N].file_size
    integer    **参数解释**：
    
    日志文件大小，单位为字节。
    
    **取值范围**：
    
    不涉及。
  download_files.[N].download_url
    string    **参数解释**：
    
    日志下载链接。
    
    **取值范围**：
    
    不涉及。
  download_files.[N].expire_time
    integer    **参数解释**：
    
    下载链接过期时间，格式为"yyyy-MM-dd HH:mm:ss"。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_url": "https://dbs-0-cn-southwest-244-*************-common.***.********.**********.huawei.com:443/**************_7e8dfe8f580043d4a424f65b51c0e1f0in07/20260325/OmaLog/20260325190036_OmaLog?AWSAccessKeyId=****************\u0026Expires=1774533318\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=*************",
  "expire_time": "2026-03-26 12:00:00",
  "file_name": "20260326090259_OmaLog",
  "file_size": 1024000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
