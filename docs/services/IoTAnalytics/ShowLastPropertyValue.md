# ShowLastPropertyValue

获取资产属性最新值

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/assets/{{asset_id}}/property-values/query-last`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IoTAnalytics ShowLastPropertyValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ShowLastPropertyValue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IoTAnalytics ShowLastPropertyValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
