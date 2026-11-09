# CreateApp

该接口用于新增应用。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`POST /v1/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    唯一标识.字符集长度2-64，仅支持字符集：英文字母、数字、下划线、中划线、点
  --description
    optional    string    body    应用描述
  --display_name
    optional    string    body    应用名称.字符集长度2-64，仅支持字符集：中文字符、英文字母、数字、下划线、中划线、点
  --eps_id
    optional    string    body    应用关联的企业项目id。企业级用户必传
  --register_type
    optional    string    body    前端默认是CONSOLE，不需要传参。rest接口无参数是API，有参数只能是：SERVICE_DISCOVERY
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM CreateApp/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateApp/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "eps_id": "string",
    "name": "string",
    "register_type": "API"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM CreateApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ebac72344bf24500b4f05651cf99e519"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
