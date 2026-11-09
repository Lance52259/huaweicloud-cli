# CreateEnv

该接口用于创建环境。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`POST /v1/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --component_id
    required    string    body    环境关联组件id；id长度不能超过36位，由大小写字母、数字组成。创建环境必传，修改环境时非必选
  --env_name
    required    string    body    环境名称
  --env_type
    required    string    body    环境类型，取值：DEV、TEST、PRE、ONLINE，不区分大小写
  --os_type
    required    string    body    OS类型，取值：LINUX、WINDOWS。创建环境必传，不可修改
  --description
    optional    string    body    描述
  --region
    optional    string    body    环境关联region。创建环境必传，不可修改
  --register_type
    optional    string    body    注册类型，取值：API、SERVICE_DISCOVERY、CONSOLE，默认值：API
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM CreateEnv/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateEnv/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component_id": "string",
    "description": "string",
    "env_name": "string",
    "env_type": "string",
    "os_type": "string",
    "region": "string",
    "register_type": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM CreateEnv/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    对象id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "530312e8bd7c4674b0af6d4beb2e23c6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
