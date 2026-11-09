# CreateRule

创建权限策略

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/permissions/rules`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --metadata.name
    required    string    body    权限策略名称
  --spec.contents.[N].resources.[N]
    optional    array<string>    body    资源列表
  --spec.contents.[N].verbs.[N]
    optional    array<string>    body    动作列表
  --spec.description
    optional    string    body    权限策略描述信息
  --spec.iamUserIDs.[N]
    optional    array<string>    body    权限策略关联的IAM用户信息
  --spec.type
    optional    string    body    权限策略类型，只允许四种类型：readonly/develop/admin/custom
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS CreateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "metadata": {
      "name": "string"
    },
    "spec": {
      "contents": [
        {
          "resources": [
            {}
          ],
          "verbs": [
            {}
          ]
        }
      ],
      "description": "string",
      "iamUserIDs": [
        {}
      ],
      "type": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    权限策略的UID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "xxxx-xxxx-xxxx-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
