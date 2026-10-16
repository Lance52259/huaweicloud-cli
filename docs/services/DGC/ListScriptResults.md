# ListScriptResults

查询脚本实例执行结果

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scripts/{{script_name}}/instances/{{instance_id}}`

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
    required    string    path    脚本实例id
  --script_name
    required    string    path    脚本名称
```

## 请求示例

```bash
hcloud DGC ListScriptResults --cli-profile=profileName --project_id=value --instance_id=value --script_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    执行状态。
    - LAUNCHING ：提交中
    - RUNNING ： 运行中
    - FINISHED：执行成功
    - FAILED：执行失败
  results.[N].message
    object    结果返回信息
  results.[N].schema
    object    元数据信息
  results.[N].rows
    object    每条结果的信息
  results.[N].rowCount
    integer    结果行数
  results.[N].inputRowCount
    integer    输入结果的行数。（dli等脚本执行会执行此结果）
  results.[N].resultCount
    integer    结果行数。（dli等脚本执行会执行此结果）
  results.[N].duration
    number    脚本运行时间
  results.[N].rawResult
    object    脚本结果信息
  message
    string    执行失败消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
