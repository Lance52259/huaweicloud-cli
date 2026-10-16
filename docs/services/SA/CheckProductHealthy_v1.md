# CheckProductHealthy

SA提供心跳接口，集成产品定时（每五分钟）发送心跳报文到态势感知，用来确认集成产品与态势感知之间的通路是否健康。

- 云服务：SA（SA）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/products/health-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SA CheckProductHealthy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA CheckProductHealthy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "company_name": "value",
    "domain_id": "value",
    "product_name": "value",
    "project_id": "value",
    "region": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SA CheckProductHealthy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
