# DeleteCluster

删除集群接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`DELETE /v1.1/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --keep_last_manual_backup
    required    integer    body    日志备份数，填写为默认填0即可。
```

## 请求示例

```bash
hcloud CDM DeleteCluster --cli-profile=profileName --project_id=value --cluster_id=value --keep_last_manual_backup=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  jobId
    string    作业ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "jobId": "ff8080815e55125a015e552eddba001a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
