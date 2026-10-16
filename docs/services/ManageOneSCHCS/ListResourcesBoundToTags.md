# ListResourcesBoundToTags

查询标签绑定的资源列表。
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:XXXXX" -X POST "https://{endpoint}/rest/tag/v3.0/tags/resources/action"  -d '{ "tags": [{ "key": "xxxx", "value": "XXXX"}],"tags_any": [{ "key": "XXXX","value": "XXXX" }], "region_id": "XXXX","resource_id": "XXXX","resource_name": "XXXX","project_id": "XXXX","resource_type": "XXXX","limit": "10","start": "0","action": "count" }'

```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/tag/v3.0/tags/resources/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    required    string    body    操作类型（区分大小写）：filter：分页查询；count：查询总记录数；accurate_query：精确查询。
  --project_id
    required    string    body    实例所属Project的ID，最大长度36个字节。
  --cloud_infra_id
    optional    string    body    实例所在资源池的ID，最大长度36个字节。
  --limit
    optional    string    body    限制每页显示的条目数量，有效值为非负整型数。
  --region_id
    optional    string    body    实例所在Region的ID，最大长度36个字节。
  --resource_id
    optional    string    body    资源ID，最大长度36个字节。
  --resource_name
    optional    string    body    资源名称，无名称时传-(中划线)，最大长度256个字节。
  --resource_type
    optional    string    body    资源类型，即云服务ServiceID，最大长度32个字节。
  --start
    optional    string    body    分页查询的起始位置，有效值为非负整型数。
  --tags.[N].id
    optional    string    body    标签ID，最大长度36个字节。
  --tags.[N].key
    optional    string    body    标签的键，最大长度36字符，由英文字母、数字、下划线、中划线、中文字符组成，不能以双下划线开头。
  --tags.[N].value
    optional    string    body    标签的值，最大长度43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --tags_any.[N].id
    optional    string    body    标签ID，最大长度36个字节。
  --tags_any.[N].key
    optional    string    body    标签的键，最大长度36字符，由英文字母、数字、下划线、中划线、中文字符组成，不能以双下划线开头。
  --tags_any.[N].value
    optional    string    body    标签的值，最大长度43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListResourcesBoundToTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListResourcesBoundToTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "cloud_infra_id": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start": "value",
    "tags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ],
    "tags_any": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ListResourcesBoundToTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "cloud_infra_id": "xxxx",
      "project_id": "xxxx",
      "region_id": "xxxx",
      "resource_id": "xxxx",
      "resource_name": "xxxx",
      "resource_type": "xxxx",
      "tags": [
        {
          "key": "xxx",
          "operate_time": "yyyy-MM-dd HH:mm:ss",
          "value": "xxx"
        }
      ]
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
