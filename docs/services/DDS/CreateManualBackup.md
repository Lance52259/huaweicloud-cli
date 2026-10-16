# CreateManualBackup

创建数据库实例的手动备份。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup.instance_id
    required    string    body    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --backup.name
    required    string    body    手动备份名称。
    取值范围：长度为4~64位，必须以字母开头（A~Z或a~z），区分大小写，可以包含字母、数字（0~9）、中划线（-）或者下划线（_），不能包含其他特殊字符。
  --backup.description
    optional    string    body    手动备份描述。
    取值范围：长度不超过256位，且不能包含>!<"&'=特殊字符。
```

## 请求示例

```bash
hcloud DDS CreateManualBackup --cli-profile=profileName --project_id=value --backup.instance_id=value --backup.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    手动备份的异步任务ID。
  backup_id
    string    手动备份ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
