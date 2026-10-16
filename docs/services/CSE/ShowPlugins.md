# ShowPlugins

查询插件列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/gateways/{{gateway_id}}/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    网关实例id
```

## 请求示例

```bash
hcloud CSE ShowPlugins --cli-profile=profileName --project_id=value --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    插件总数。
  data.[N].imagePullPolicy
    string    拉取OCI镜像的行为
  data.[N].imagePullSecret
    string    拉取OCI 镜像的凭据
  data.[N].phase
    string    确定插件将在过滤器链中的何处注入。
  data.[N].pluginConfig
    object    传递给插件的配置。
  data.[N].pluginName
    string    插件名。
  data.[N].priority
    integer    插件的调用优先级。
  data.[N].sha256
    string    用于校验插件和容器的校验和。
  data.[N].url
    string    插件或容器的下载地址。
  data.[N].verificationKey
    string    校验值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "imagePullPolicy": "UNSPECIFIED_POLICY",
      "imagePullSecret": "string",
      "phase": "UNSPECIFIED_PHASE",
      "pluginConfig": {},
      "pluginName": "string",
      "priority": 0,
      "sha256": "string",
      "url": "string",
      "verificationKey": "string"
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
