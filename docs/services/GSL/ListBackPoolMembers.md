# ListBackPoolMembers

查询后向流量池成员列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/back-pools/{{back_pool_id}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GSL ListBackPoolMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListBackPoolMembers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GSL ListBackPoolMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
