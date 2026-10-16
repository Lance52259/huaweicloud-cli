# ShowServiceConfigDetail

查询服务配置信息详情

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/service-config/{service_name}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/service-config/{{service_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn。
  --service_name
    required    string    path    服务名，与service中的name对应。由不带<、>的字符组成，长度范围1~255
  --region_id
    optional    string    query    regionId
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowServiceConfigDetail --cli-profile=profileName --service_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "auth_ignore_paths_regex": "",
    "csrf_methods": [
      "POST",
      "PUT",
      "DELETE",
      "PATCH"
    ],
    "maintenance_service": [
      "vpc"
    ],
    "session_touch_ignore": "",
    "support_regions": [
      "beta-xen"
    ],
    "token_ignore_paths_regex": ""
  },
  "service_name": "vpc"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
