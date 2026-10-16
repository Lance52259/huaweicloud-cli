# DisableCcspInstance

停用密码服务实例的业务功能
> 只有当密码服务实例处于“启用”状态时，方可调用此接口

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/instances/{{instance_id}}/disable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    密码服务实例ID
```

## 请求示例

```bash
hcloud CPCS DisableCcspInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "5e1da516-579a-4ac2-9775-ea6f803a2680"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
