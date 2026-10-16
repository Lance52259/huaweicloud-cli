# ListBackPoolMembers

查询后向流量池成员列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/back-pools/{{back_pool_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --back_pool_id
    required    integer    path    流量池标识
  --billing_cycle
    required    string    query    账期，例如：2021-04
  --cid
    optional    string    query    容器ID
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    页码
```

## 请求示例

1. 执行 `hcloud GSL ListBackPoolMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListBackPoolMembers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "back_pool_id": 1
  },
  "query": {
    "billing_cycle": "value",
    "cid": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GSL ListBackPoolMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页记录数
  offset
    integer    页码
  count
    integer    当前流量池的成员总数
  pool_members.[N].id
    integer    流量池标识
  pool_members.[N].cid
    string    容器ID
  pool_members.[N].sim_price_plan_id
    integer    套餐订购实例ID
  pool_members.[N].flow_used
    number    已用流量(查询账期所在月份), 单位MB
  pool_members.[N].sim_status
    integer    卡当前状态：11-未激活，13-可激活，14-已停用，20-在用，30-已拆机
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "pool_members": [
    {
      "cid": "89860XXXXXXXXXXXXXX",
      "flow_used": 0,
      "id": 100000001,
      "sim_price_plan_id": 455000000000,
      "sim_status": 20
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "GSL.00011004",
  "error_msg": "账期不合法，请检查！"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
