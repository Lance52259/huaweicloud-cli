# ListApisBoundWithSignatureKey

查询某个签名密钥上已经绑定的API列表。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/sign-bindings/binded-apis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --api_id
    required    string    query    API的编号
  --sign_id
    required    string    query    签名密钥编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    环境编号
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG ListApisBoundWithSignatureKey/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisBoundWithSignatureKey/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "api_id": "value",
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "sign_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG ListApisBoundWithSignatureKey/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    本次查询满足条件的总数
  size
    integer    本次查询返回的列表长度
  bindings.[N].publish_id
    string    API的发布编号
  bindings.[N].api_id
    string    API编号
  bindings.[N].sign_secret
    string    签名密钥的密钥
  bindings.[N].group_name
    string    API所属分组的名称
  bindings.[N].sign_id
    string    签名密钥的编号
  bindings.[N].sign_key
    string    签名密钥的key
  bindings.[N].binding_time
    string    绑定时间
  bindings.[N].env_id
    string    API所属环境的编号
  bindings.[N].env_name
    string    API所属环境的名称
  bindings.[N].sign_name
    string    签名密钥的名称
  bindings.[N].api_type
    integer    API类型
  bindings.[N].api_name
    string    API名称
  bindings.[N].id
    string    绑定关系的ID
  bindings.[N].api_remark
    string    API描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bindings": [
    {
      "api_id": "d85c502a-f916-47e8-bba0-50537a2d1af2",
      "api_name": "aaa",
      "api_remark": "",
      "api_type": 1,
      "binding_time": "2018-02-07T07:08:51Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "asd",
      "id": "4588ec6f5dab4f67b298dc693f58029e",
      "publish_id": "3a793b65a9034bdfae08924f149bfsda",
      "sign_id": "3a793b65a9034bdfae08924f149bfb4a",
      "sign_key": "abcd_123456789789",
      "sign_name": "signature01",
      "sign_secret": "sig******ret"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
