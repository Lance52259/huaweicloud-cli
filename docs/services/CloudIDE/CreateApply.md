# CreateApply

create a join-request

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/join-request`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --email
    optional    string    body    the email of user
  --invitation_code
    optional    string    body    the invitation_code
  --name
    optional    string    body    the name of user
  --organization
    optional    string    body    the organization of user
  --phone_number
    optional    string    body    the phone_number of user
  --region
    optional    string    body    the region of user
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE CreateApply --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateApply --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "email": "xxx@codeartssnap.com",
    "invitation_code": "gouliguojiashengsiyi",
    "name": "xxx",
    "organization": "huawei",
    "phone_number": "13666666666",
    "region": "北京"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE CreateApply --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    the message of join-request
  status
    string    the status of join-request(success/error/conflict)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "null",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
