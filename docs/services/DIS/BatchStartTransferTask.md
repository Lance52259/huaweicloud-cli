# BatchStartTransferTask

此接口用于批量启动转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    需要查询的通道名称。
  --action
    required    string    body    转储任务操作，目前支持：
    
    - start：启动转储任务
  --tasks.[N].id
    required    string    body    转储任务ID
```

## 请求示例

```bash
hcloud DIS BatchStartTransferTask --cli-profile=profileName --project_id=value --stream_name=value --action=value --tasks.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
