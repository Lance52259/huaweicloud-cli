# ShowHttpStatistics

查询安全总览请求数据

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/stat/http/overviews/statistics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --from
    required    integer    query    起始时间
  --to
    required    integer    query    结束时间
  --domain_name
    optional    string    query    域名
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EdgeSec ShowHttpStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "to": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EdgeSec ShowHttpStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].attack_category
    string    攻击类别
  [N].stat_num
    integer    统计数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "attack_category": "PRECISE",
    "stat_num": 100
  },
  {
    "attack_category": "CC",
    "stat_num": 100
  },
  {
    "attack_category": "CRAWLER",
    "stat_num": 100
  },
  {
    "attack_category": "WEB_ATTACK",
    "stat_num": 100
  },
  {
    "attack_category": "ATTACK",
    "stat_num": 100
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
