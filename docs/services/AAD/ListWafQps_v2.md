# ListWafQps

查询请求QPS

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/waf-info/flow/qps`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --value_type
    required    string    query    用于 QPS、带宽: 平均值 mean、峰值 peak;用于 响应状态码: 源站返回值 source 、高防返回值 proxy
  --domains
    optional    string    query    不传时代表全部域名
  --end_time
    optional    string    query    结束时间（毫秒时间戳）
  --limit
    optional    integer    query    限制条数
  --offset
    optional    integer    query    偏移量
  --overseas_type
    optional    integer    query    实例类型，0-大陆，1-海外
  --recent
    optional    string    query    枚举值：yesterday,today,3days,1week,1month
    与开始结束时间不同时为空
  --start_time
    optional    string    query    开始时间（毫秒时间戳）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD ListWafQps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListWafQps/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domains": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "overseas_type": 1,
    "recent": "value",
    "start_time": "value",
    "value_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD ListWafQps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  curve.[N].time
    integer    时间戳
  curve.[N].total
    integer    请求总量
  curve.[N].attack
    integer    攻击总量
  curve.[N].basic
    integer    web基础防护
  curve.[N].cc
    integer    频率控制
  curve.[N].custom_custom
    integer    精准防护
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "curve": [
    {
      "attack": 13,
      "basic": 84,
      "cc": 18,
      "custom_custom": 29,
      "time": 33,
      "total": 33
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
