# ShowLastPropertyValue

获取资产属性最新值

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/assets/{{asset_id}}/property-values/query-last`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产ID
  --property_filter.[N].operator
    optional    string    body    过滤操作方式,当前仅支持“=”
  --property_filter.[N].property_name
    optional    string    body    过滤属性名称，正则："^[a-zA-Z0-9_]{1,64}$"
  --property_filter.[N].value
    optional    object    body    过滤属性值
  --property_names.[N]
    optional    array<string>    body    属性名称
  --tags.{*}
    optional    object    body    对property按指定tags标签进行过滤查询，填入资产标签属性的属性名与属性值，不可为空，例如 {"tagPropertyA": "id0001"}；注意，标签过滤只对打上标签时刻之后的数据生效，打标签之前的数据不能通过标签过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics ShowLastPropertyValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ShowLastPropertyValue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "property_filter": [
      {
        "operator": "value",
        "property_name": "value",
        "value": "value"
      }
    ],
    "property_names": [
      {}
    ],
    "tags": {
      "{*}": "value"
    }
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics ShowLastPropertyValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  properties.[N].property_name
    string    资产属性名称
  properties.[N].value
    object    资产属性值
  properties.[N].timestamp
    string    资产属性值最后更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "properties": [
    {
      "property_name": "string",
      "timestamp": "2021-01-08T02:03:41.907Z",
      "value": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
