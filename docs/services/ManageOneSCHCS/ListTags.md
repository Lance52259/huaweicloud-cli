# ListTags

查询标签列表，支持标签列表分页，模糊查询和排序。
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tag/v3.0/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --key
    optional    string    query    标签的key，最大长度36字符。
  --limit
    optional    string    query    限制每页显示的条目数量，有效值为非负整型数。
  --order_field
    optional    string    query    排序字段，排序字段为key、value、update_time中其中一种。
  --order_method
    optional    string    query    排序类型，包含升序（asc）和降序（desc）。
  --start
    optional    string    query    分页查询的起始位置，有效值为非负整型数。
  --value
    optional    string    query    标签的键值，最大长度43字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "key": "value",
    "limit": "value",
    "order_field": "value",
    "order_method": "value",
    "start": "value",
    "value": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "sourceTotal": "2",
      "update_time": "YYYYMMDDHH24MISS",
      "value": "value1"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
