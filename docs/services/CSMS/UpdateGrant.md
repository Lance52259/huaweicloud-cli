# UpdateGrant

更新授权

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/csms/grants`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    query    资源ID
  --grantee_target_id
    required    string    body    被授权id
  --grantee_type
    required    string    body    被授权类型，（0：USER；2：GROUP）个人，群组
  --resource_id
    required    string    body    资源id
  --type
    required    string    body    资源类型（SECRET、GROUP）
  --validity_time
    optional    string    body    有效期截止时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS UpdateGrant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS UpdateGrant --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "grantee_target_id": "string",
    "grantee_type": "string",
    "resource_id": "string",
    "type": "string",
    "validity_time": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "resource_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS UpdateGrant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.uuid
    string    授权id，授权给个人时存在
  data.resourceId
    string    资源id
  data.type
    string    授权类型（SECRET，GROUP）
  data.granteeUser
    string    授权目标用户id
  data.createTime
    integer    创建时间
  data.updateTime
    integer    更新时间
  data.validityTime
    integer    有效期
  data.state
    integer    状态
  data.signature
    string    签名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "createTime": "2022-11-09 16:37:24",
    "granteeUser": "user_01",
    "resourceId": "43d643d2-95ec-4b0f-8020-a84f3ce931cc",
    "signature": "",
    "state": 0,
    "type": "SECRET",
    "updateTime": "2022-11-09 16:37:24",
    "uuid": "1c087a48-0d48-4222-9d34-ae43d30b27d2",
    "validityTime": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
