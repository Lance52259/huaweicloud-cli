# ListTemplatesTwo

设置仓库是公开状态还是私有状态

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`PUT /v2/repositories/{{repository_uuid}}/template-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_uuid
    required    string    path    仓库id
  --template_type
    required    string    body    模板类型
  --code_description
    optional    string    body    代码模板描述
  --code_title
    optional    string    body    代码模板名称
  --creator_name
    optional    string    body    创建者名称
  --entertype.[N]
    optional    array<string>    body    模板类型
  --languages.[N]
    optional    array<string>    body    模板语言
  --plateform.[N]
    optional    array<string>    body    模板平台
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "code_description": "string",
    "code_title": "string",
    "creator_name": "string",
    "entertype": [
      {}
    ],
    "languages": [
      {}
    ],
    "plateform": [
      {}
    ],
    "template_type": "string"
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result
    string    响应结果
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
