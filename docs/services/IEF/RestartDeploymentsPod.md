# RestartDeploymentsPod

重启部署下的应用实例

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/edgemgr/deployments/{{deployment_id}}/pods/{{pod_name}}/restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --deployment_id
    required    string    path    应用部署ID
  --pod_name
    required    string    path    应用实例名称
```

## 请求示例

```bash
hcloud IEF RestartDeploymentsPod --cli-profile=profileName --project_id=value --deployment_id=value --pod_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
