# CreateAuthorizingApps

APP创建成功后，还不能访问API，如果想要访问某个环境上的API，需要将该API在该环境上授权给APP。授权成功后，APP即可访问该环境上的这个API。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/app-auths`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --api_ids.[N]
    required    array<string>    body    API的编号列表，可以选择租户自己的API，也可以选择从云商店上购买的API。
  --app_ids.[N]
    required    array<string>    body    APP的编号列表
  --env_id
    required    string    body    需要授权的环境编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateAuthorizingApps/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateAuthorizingApps/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_ids": [
      {}
    ],
    "app_ids": [
      {}
    ],
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateAuthorizingApps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  auths.[N].api_id
    string    API编号
  auths.[N].auth_result
    string    授权结果：
    - SUCCESS：授权成功
    - SKIPPED：跳过
  auths.[N].auth_time
    string    授权时间
  auths.[N].id
    string    授权关系编号
  auths.[N].app_id
    string    APP编号
  auths.[N].auth_role
    string    授权者：
    - PROVIDER：API提供者授权
    - CONSUMER：API消费者授权
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "auths": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "app_id": "f8c6ea15-0d1b-4c5b-bd4b-911610bd3b3e",
      "auth_result": "SUCCESS",
      "auth_role": "PROVIDER",
      "auth_time": "2018-03-30T09:37:43.490197204Z",
      "id": "dffcaff92d144135a9f420fcd485bbf3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
