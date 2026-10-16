# ShowHttpAttackTopStats

查询HTTP攻击TOP数据

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/stat/http-attack-top`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_by
    required    string    query    分组类型。响应值按分组类型进行统计，类型可为：host（请求的服务器域名）、sip（请求的客户端IP）、url（请求URL）、rule（自定义的策略类型描述）、user-agent（用户代理）、method（请求方法）、country（国家维度统计）。
  --stat_type
    required    string    query    指标类型。例如：req_num（请求次数）、bw（带宽）。目前只支持req_num
  --time_type
    required    string    query    时间枚举（LATEST（最近30mins）、TODAY（今天）、CUSTOMIZE（自定义，昨天到近30天任意整数天内））
  --domain_name
    optional    string    query    域名
  --end_time
    optional    integer    query    结束时间
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --limit
    optional    integer    query    限制Top数量(不超过100，默认为10)
  --start_time
    optional    integer    query    开始时间
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowHttpAttackTopStats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpAttackTopStats --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "limit": 1,
    "start_time": 1,
    "stat_type": "value",
    "time_type": "value"
  }
}
```

```bash
hcloud EdgeSec ShowHttpAttackTopStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  end_time
    integer    结束时间
  group_by
    string    分组类型
  start_time
    integer    开始时间
  stat_type
    string    指标类型
  values
    array    -
  values.key
    string    对应请求参数group_by的子类别。例如在Http攻击分布统计接口中，group_by为action时，key可为：log、block、captcha、js_challenge；在Http攻击Top接口中，group_by为url时，key可为请求的URL，例：/abc。
  values.value
    integer    攻击请求数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": 0,
  "group_by": "string",
  "start_time": 0,
  "stat_type": "string",
  "values": [
    {
      "key": "string",
      "value": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
