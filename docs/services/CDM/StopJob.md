# StopJob

停止作业接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`PUT /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud CDM StopJob --cli-profile=profileName --project_id=value --cluster_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  validation-result.[N].message
    string    错误描述
  validation-result.[N].status
    string    ERROR,WARNING
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
