# CreateApp

创建应用

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    body    应用名称
  --subnet_id
    required    string    body    应用所属的VPC的子网ID
  --subnet_name
    required    string    body    应用所属的VPC的子网名称
  --vpc_id
    required    string    body    应用所属的VPC的ID
  --vpc_name
    required    string    body    应用所属的VPC的名称
  --description
    optional    string    body    应用描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS CreateApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS CreateApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "string",
    "description": "string",
    "subnet_id": "string",
    "subnet_name": "string",
    "vpc_id": "string",
    "vpc_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    创建出来的应用的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
