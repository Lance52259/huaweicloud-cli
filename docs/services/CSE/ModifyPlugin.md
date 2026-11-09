# ModifyPlugin

修改插件。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/gateways/{{gateway_id}}/plugins/{{plugin_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSE ModifyPlugin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ModifyPlugin --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "imagePullPolicy": "UNSPECIFIED_POLICY",
    "imagePullSecret": "string",
    "phase": "UNSPECIFIED_PHASE",
    "pluginConfig": {},
    "pluginName": "string",
    "priority": 0,
    "sha256": "string",
    "url": "string",
    "verificationKey": "string"
  },
  "path": {
    "gateway_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE ModifyPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
