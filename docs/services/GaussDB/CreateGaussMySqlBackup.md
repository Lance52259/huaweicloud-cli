# CreateGaussMySqlBackup

创建手动备份。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    body    实例ID，严格匹配UUID规则。
  --name
    required    string    body    备份名称。
    
    取值范围：最小为4个字符，最大为64个字符且不超过64个字节（注意：一个中文字符占用3个字节），必须以字母或中文开头，区分大小写，可以包含字母、数字、中划线、下划线或中文，不能包含其他特殊字符。
  --description
    optional    string    body    备份描述，不能包含>!<"&'=特殊字符，不大于256个字符。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateGaussMySqlBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlBackup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "instance_id": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateGaussMySqlBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  backup.id
    string    备份ID
  backup.name
    string    备份名称。
  backup.description
    string    备份描述。
  backup.begin_time
    string    备份开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”，其中T指时间字段的开始；Z指时区偏移量。
  backup.status
    string    备份状态，取值：
    - BUILDING：备份中。
    - COMPLETED：备份完成。
    - FAILED：备份失败。
    - AVAILABLE：备份可用。
  backup.type
    string    备份类型，取值：
    - manual：手动全量备份。
  backup.instance_id
    string    实例ID。
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "backup": {
    "begin_time": "2020-07-07T01:17:05+0800",
    "description": "手动备份",
    "id": "2f4ddb93-b901-4b08-93d8-1d2e472f30fe",
    "instance_id": "ef25188419f941309882d2986b2210b9in07",
    "name": "backup-1",
    "status": "BUILDING",
    "type": "manual"
  },
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
