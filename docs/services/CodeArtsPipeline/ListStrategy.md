# ListStrategy

获取策略列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/tenant/rule-sets/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --include_tenant_rule_set
    required    boolean    query    是否包含租户级规则
  --limit
    required    integer    query    每页显示的条目数量
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --cloud_project_id
    optional    string    query    项目ID
  --is_valid
    optional    boolean    query    是否有效
  --name
    optional    string    query    策略名称，用于模糊查询
  --type
    optional    string    query    策略类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_project_id": "value",
    "include_tenant_rule_set": true,
    "is_valid": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "30782f30c92e4c1dbc3c596075970d67",
      "is_public": false,
      "is_valid": true,
      "level": "tenant",
      "name": "DJtest创建租户级策略-apitest-rKaG",
      "operate_time": 1692695390000,
      "operator": "devcloud_xxx",
      "version": "67e915e472554f719abe513c28728d9f"
    },
    {
      "id": "4f5fb96022974a2781174584f799d8c2",
      "is_public": false,
      "is_valid": true,
      "level": "tenant",
      "name": "DJtest创建租户级策略-apitest-S190",
      "operate_time": 1692695390000,
      "operator": "devcloud_xxx",
      "version": "61ebfef577c34406b5647ac1d83e7bb8"
    }
  ],
  "total": 333
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
