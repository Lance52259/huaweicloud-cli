# ShowJobInstance

查询作业实例详情

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_name}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --instance_id
    required    string    path    作业实例id.
  --job_name
    required    string    path    作业名称.
```

## 请求示例

```bash
hcloud DLF ShowJobInstance --cli-profile=profileName --project_id=value --instance_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    -
  planTime
    integer    -
  startTime
    integer    -
  endTime
    integer    -
  executeTime
    integer    -
  instancesId
    string    -
  total
    integer    -
  nodes.[N].nodeName
    string    -
  nodes.[N].status
    string    -
  nodes.[N].planTime
    integer    -
  nodes.[N].startTime
    integer    -
  nodes.[N].endTime
    integer    -
  nodes.[N].executeTime
    integer    -
  nodes.[N].nodeType
    string    -
  nodes.[N].retryTimes
    integer    -
  nodes.[N].instanceId
    integer    -
  nodes.[N].inputRowCount
    integer    -
  nodes.[N].outputRowCount
    integer    -
  nodes.[N].logPath
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
