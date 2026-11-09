# InvokeEndpointProxy

代理调用外部服务接口。

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/serviceconnection/endpointproxy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --authorization.parameters
    optional    object    body    **参数解释**：
    鉴权参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --authorization.scheme
    optional    string    body    **参数解释**：
    鉴权模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --data
    optional    object    body    -
  --datasource_name
    optional    string    body    数据源名称
  --endpoint_uuid
    optional    string    body    接入点uuid
  --is_inner
    optional    boolean    body    -
  --module_id
    optional    string    body    模块id
  --project_uuid
    optional    string    body    项目uuid
  --region_name
    optional    string    body    区域名
  --url
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline InvokeEndpointProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline InvokeEndpointProxy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorization": {
      "parameters": "{\"ak\":\"1111\",\"code\":null,\"state\":null,\"redirectURI\":null,\"sk\":null}",
      "scheme": "endpoint-auth-scheme-aksk"
    },
    "data": "{\"datasource\":{\"displayName\":\"构建任务\",\"value\":\"2\",\"icon\":\"img/codeci.png\"},\"newdeploy_package_url\":{\"displayName\":\"\",\"value\":\"\"},\"faq_url\":\"https://support.huaweicloud.com/deployman_faq/deployman_faq_0014.html\",\"controller_enabled\":[{\"displayName\":\"启用\",\"value\":\"1\",\"checked\":true}],\"visibleRule\":\"{}\",\"codeci_task_no\":{\"displayName\":\"Latest\",\"value\":\"Latest\"}}",
    "datasource_name": "codeciBuildJobs",
    "endpoint_uuid": "",
    "is_inner": true,
    "module_id": "devcloud2018.innerendpoint.service_interfaces",
    "project_uuid": "55a5fc82bae34c0b92ef7744ab086905",
    "region_name": "cn-north-7",
    "url": ""
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline InvokeEndpointProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "id": "5bf0e61e801b4ca89e6835842f34e489",
      "jobName": "cloudbuild-1567736983439-93"
    },
    {
      "id": "158144ec7c514d1ea693cea23aa30438",
      "jobName": "cloudbuild-1565063593004-76"
    },
    {
      "id": "6e098978c35b4359ba4a1180a8e62ce6",
      "jobName": "sdfsdfsdfsdfsf"
    },
    {
      "id": "0c022e6a6ddf4e3ea6b38b0a5b0b16c2",
      "jobName": "cloudbuild-1563500084047-95"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
