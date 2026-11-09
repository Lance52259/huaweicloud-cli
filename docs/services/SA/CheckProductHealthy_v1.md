# CheckProductHealthy

SA提供心跳接口，集成产品定时（每五分钟）发送心跳报文到态势感知，用来确认集成产品与态势感知之间的通路是否健康。

- 云服务：SA（SA）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/products/health-check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --company_name
    required    string    body    数据源产品所属公司的名称。
  --domain_id
    required    string    body    数据源产品所属账号的ID。
  --product_name
    required    string    body    数据源产品的名称。
  --project_id
    required    string    body    数据源产品所属项目的ID。
  --region
    required    string    body    数据源产品所在区域。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SA CheckProductHealthy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CheckProductHealthy/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "company_name": "xxx",
    "domain_id": "dfaf9864b95c448797b5dc0f0xxxxxxx",
    "product_name": "xxx",
    "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "region": "xx-xx-1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SA CheckProductHealthy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "sa.00000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "sa.00000012",
  "error_msg": "Invalid user token!"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "sa.00000010",
  "error_msg": "Access denied."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "sa.00000008",
  "error_msg": "System inner error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
