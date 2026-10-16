# ShowHttpStatistics

查询安全总览请求数据

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/stat/http/overviews/statistics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud EdgeSec ShowHttpStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud EdgeSec ShowHttpStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attack_category
    string    攻击类别
  stat_num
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
