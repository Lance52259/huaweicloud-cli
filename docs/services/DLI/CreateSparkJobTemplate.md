# CreateSparkJobTemplate

该API用于创建作业模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --body
    required    string    body    模板内容
  --name
    required    string    body    名字
  --type
    required    string    body    类型。SQL：sql模板。SPARK：spark模板。
  --description
    optional    string    body    描述信息
  --group
    optional    string    body    分组
  --language
    optional    string    body    语言
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateSparkJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateSparkJobTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "body": "string",
    "description": "string",
    "group": "string",
    "language": "string",
    "name": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateSparkJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
