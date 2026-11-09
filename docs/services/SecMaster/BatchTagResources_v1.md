# BatchTagResources

为指定实例批量添加标签
标签管理服务需要使用该接口批量管理实例的标签。
一个资源上最多有20个标签。

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    key符合3.1 KEY字符集规范
  --sys_tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
    value符合3.2 VALUE字符集规范。
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    key符合3.1 KEY字符集规范
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
    value符合3.2 VALUE字符集规范。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster BatchTagResources/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster BatchTagResources/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster BatchTagResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
