# ListUsageInfos

获取租户订单已用资源信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/domain/usage`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    query    项目ID
```

## 请求示例

```bash
hcloud Cloudtest ListUsageInfos --cli-profile=profileName --project_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].name
    string    资源名称
  value.[N].id
    string    资源标识
  value.[N].amount
    string    资源总量
  value.[N].used
    string    已消耗用量
  value.[N].used_percent
    integer    资源已用容量百分比,例如80% 值为80
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": [
    {
      "amount": "10",
      "id": "12345678911",
      "name": "testcase",
      "usage_info": [
        null
      ],
      "used": "0",
      "used_percent": 80
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
