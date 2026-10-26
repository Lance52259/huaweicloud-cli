# ListUriMapping

查询uri-mapping信息列表

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/uri-mapping"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/uri-mapping`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn。
  --is_region_empty
    optional    string    query    是否查询regionId为空的数据
  --method
    optional    string    query    按照方法查询，由不包含”<“、”>“的字符组成，长度范围1~50。
  --page
    optional    integer    query    分页查询的页数,1-999。
  --region_id
    optional    string    query    所属区域
  --service
    optional    string    query    按照源服务名查询。由单个*或字母字符、数字、“_”和“-”组成，长度范围是1~255个字符。
  --size
    optional    integer    query    分页查询时每页数据条数,0-99,为0时默认查全量
  --target_service
    optional    string    query    按照目标服务名查询，由单个*或字母字符、数字、“_”和“-”组成，长度范围是1~255个字符。
  --uri
    optional    string    query    源地址，不带“<”或“>”的字符组成，长度范围是1~512个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListUriMapping --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUriMapping --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "is_region_empty": "value",
    "method": "value",
    "page": 1,
    "region_id": "value",
    "service": "value",
    "size": 1,
    "target_service": "value",
    "uri": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListUriMapping --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "UriMappings": [
    {
      "id": "e5c9831cd3294eeda5ba3dd1a0460921",
      "method": "GET|POST|PUT|DELETE ",
      "mode": "FULL",
      "region_id:": "xx-xx-xxx",
      "service": "motaskcenterservice",
      "target_protocol": "https",
      "target_serivce": "en-motaskcenterservice",
      "target_uri": "/rest/task/v3.0/timerRequest/tasks",
      "uri": "/rest/task/v3.0/timerRequest/tasks",
      "var_pattern": ""
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
