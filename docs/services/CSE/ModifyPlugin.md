# ModifyPlugin

修改插件。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/gateways/{{gateway_id}}/plugins/{{plugin_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    网关实例id
  --plugin_id
    required    string    path    插件id
  --imagePullPolicy
    optional    string    body    拉取OCI镜像的行为
  --imagePullSecret
    optional    string    body    拉取OCI 镜像的凭据
  --phase
    optional    string    body    确定插件将在过滤器链中的何处注入。
  --pluginConfig
    optional    object    body    传递给插件的配置。
  --pluginName
    optional    string    body    插件名。
  --priority
    optional    integer    body    插件的调用优先级。
  --sha256
    optional    string    body    用于校验插件和容器的校验和。
  --url
    optional    string    body    插件或容器的下载地址。
  --verificationKey
    optional    string    body    校验值。
```

## 请求示例

1. 执行 `hcloud CSE ModifyPlugin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ModifyPlugin --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "imagePullPolicy": "value",
    "imagePullSecret": "value",
    "phase": "value",
    "pluginConfig": "value",
    "pluginName": "value",
    "priority": 1,
    "sha256": "value",
    "url": "value",
    "verificationKey": "value"
  },
  "path": {
    "gateway_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE ModifyPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  imagePullPolicy
    string    拉取OCI镜像的行为
  imagePullSecret
    string    拉取OCI 镜像的凭据
  phase
    string    确定插件将在过滤器链中的何处注入。
  pluginConfig
    object    传递给插件的配置。
  pluginName
    string    插件名。
  priority
    integer    插件的调用优先级。
  sha256
    string    用于校验插件和容器的校验和。
  url
    string    插件或容器的下载地址。
  verificationKey
    string    校验值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
