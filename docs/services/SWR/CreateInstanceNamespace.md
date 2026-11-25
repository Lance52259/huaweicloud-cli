# CreateInstanceNamespace

创建命名空间

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/namespaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --metadata.public
    required    string    body    是否公开，可选true、false
  --namespace_name
    required    string    body    命名空间名称，小写字母或数字开头，后面跟小写字母、数字、点、下划线或中划线（其中点、下划线、中划线不能直接连续），小写字母或数字结尾，1-64个字符。
  --metadata.auto_scan
    optional    string    body    上传制品时，是否自动触发制品扫描，可选true、false
  --metadata.prevent_vul
    optional    string    body    是否开启制品阻断，可选true、false
  --metadata.severity
    optional    string    body    阻断开启的场景下，如果存在漏洞，并且存在的漏洞严重程度高于此处定义的级别，则无法拉取镜像。可选值为"none", "low", "medium", "high", "critical"。
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符。
  --tags.[N].value
    optional    string    body    标签值，每个值最大长度255个unicode字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR CreateInstanceNamespace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateInstanceNamespace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "metadata": {
      "auto_scan": "true",
      "prevent_vul": "true",
      "public": "true",
      "severity": "none"
    },
    "namespace_name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR CreateInstanceNamespace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    integer    命名空间ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
