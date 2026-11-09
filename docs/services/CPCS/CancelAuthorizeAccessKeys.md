# CancelAuthorizeAccessKeys

密码服务集群解除对访问密钥的授权

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/de-authorize-access-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    所需要解除授权的密码集群ID
  --access_key_ids.[N]
    required    array<string>    body    需要被解除授权的访问密钥的ID列表，若需要解除所有访问密钥的授权，则仅传入一个元素，且该元素值为“all”，如body为“{"access_key_ids": ["all"]}”
  --app_id
    required    string    body    应用ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS CancelAuthorizeAccessKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS CancelAuthorizeAccessKeys --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_key_ids": [
      {}
    ],
    "app_id": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS CancelAuthorizeAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_keys.[N]
    array<string>    访问密钥ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_keys": [
    "all"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
