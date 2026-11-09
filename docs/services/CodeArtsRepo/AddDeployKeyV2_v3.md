# AddDeployKeyV2

添加部署密钥

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/deploy-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    仓库主键id
  --application
    required    string    body    部署使用的SSH密钥的来源
  --can_push
    required    boolean    body    部署使用的SSH密钥是否可以推送代码
  --key
    required    string    body    部署使用的SSH密钥
  --key_title
    required    string    body    部署使用的SSH密钥名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application": "string",
    "can_push": true,
    "key": "string",
    "key_title": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.can_push
    boolean    是否允许推送
  result.created_at
    string    部署密钥新建时间
  result.key
    string    部署密钥
  result.key_id
    string    部署密钥id
  result.key_title
    string    部署密钥名称
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "key": "ssh-rsa AAAAB3NzaC1yc2EA*********************************************************U7xcma6HU8nj1E0i46VObWyOONl3gh142BV repo@huawei.com",
    "key_id": "1034546",
    "key_title": "repo@huawei.com"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
