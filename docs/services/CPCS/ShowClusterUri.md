# ShowClusterUri

获取密码服务管理界面URL
> URL存在有效期，URL失效后无法跳转管理界面，需要重新获取URL

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/uri`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    密码集群ID
```

## 请求示例

```bash
hcloud CPCS ShowClusterUri --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uri
    string    集群业务管理跳转链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "uri": "https://52.160.112.119:8866/cpcs/login?authorizeCode=6c44bea9261f4165bbef699377f9146f\u0026tenantName=user111\u0026userName=TENANT_OPERATOR_909ed38bf47f4cef95e9aeeb17940f48\u0026regionName=cn-up86-0127\u0026backUrl=https%3A%2F%2Fconsole.shengjibeta.com%2Fdew%2F%3Fregion%3Dcn-up86-0127%23%2Fdew%2Fcpcs%2Foverview\u0026signature=-MFyOa2xWEV9LwvzGztPRhUpmvEvIMEygDOqoi8fD7xSRYtyX9oRjbbPXKG9Sh38K6ARSUBkjzt_9L46GgzPuw"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
