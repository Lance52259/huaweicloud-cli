# DeleteJob

删除作业接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`DELETE /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --job_name
    required    string    path    作业名称
```

## 请求示例

```bash
hcloud CDM DeleteJob --cli-profile=profileName --project_id=value --cluster_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 500）

```json
{
  "errCode": "Cdm.0100",
  "externalMessage": "Job[jdbc2hive] doesn't exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
