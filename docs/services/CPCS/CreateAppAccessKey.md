# CreateAppAccessKey

创建访问密钥

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --key_name
    required    string    body    访问密钥名称
  --access_key
    optional    string    body    访问密钥ak，默认为空，系统自动生成
  --secret_key
    optional    string    body    访问密钥sk，默认为空，系统自动生成
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS CreateAppAccessKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS CreateAppAccessKey --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_key": "string",
    "key_name": "string",
    "secret_key": "string"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS CreateAppAccessKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key_id
    string    访问密钥的id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
