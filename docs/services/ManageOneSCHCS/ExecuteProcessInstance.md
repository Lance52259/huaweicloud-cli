# ExecuteProcessInstance

操作执行流

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vapp/v3.0/projects/{{project_id}}/stacks/{{stack_id}}/actions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stack_id
    required    string    path    实例ID，长度为1到36位。
  --action
    optional    string    body    流程实例的action。action类型有terminate和retry，terminate表示终止，retry表示重试。
  --execution_id
    optional    string    body    执行流程ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ExecuteProcessInstance --cli-profile=profileName --project_id=value --stack_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_task_id": "a2cde6a2-3605-499e-aa0d-cc02464b5f17"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
