# ListPreTags

查询预定义标签(老)。
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:" -X GET "https://{endpoint}/v1.0/tags?tag_types=predefine"

```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v1.0/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --projects
    optional    string    query    项目ID，废弃参数已无作用
  --resource_types
    optional    string    query    资源标签，废弃参数已无作用
  --tag_types
    optional    string    query    标签类型，不能出现特殊字符如;=!等，最长36个字符
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListPreTags --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "ENV1",
      "value": "DEV1,DEV2,DEV3"
    },
    {
      "key": "ENV2",
      "value": "DEV2"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
