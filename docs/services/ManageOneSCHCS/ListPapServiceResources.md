# ListPapServiceResources

查询云服务的资源。

curl命令调用示例:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X get https:/{endpoint}/rest/vdc/v3.0/PAP/services/4c232b325ea64e869c89a0de184b19b9/resources
```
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
- 请求方式：`GET /rest/vdc/v3.0/PAP/services/{{service_id}}/resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    云服务ID。
  --status
    optional    string    query    状态。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListPapServiceResources --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "id": "fffba6d527b64f2cb001375d54062308",
      "resourceInfo": {
        "description": {
          "en-us": "English Description",
          "zh-cn": "中文描述"
        },
        "link": {
          "en-us": "http://xxx",
          "zh-cn": "http://yyy"
        },
        "name": "VPC01078_res01SqZZpGuX",
        "resource_path": {
          "link_en-us": "http://xxx",
          "link_zh-cn": "http://xxx",
          "name_en-us": "OBS Bucket Path",
          "name_zh-cn": "OBS桶路径"
        },
        "status": "Enabled",
        "version": "1.0"
      },
      "serviceId": "4c232b325ea64e869c89a0de184b19b9"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
