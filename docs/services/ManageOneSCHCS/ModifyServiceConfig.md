# ModifyServiceConfig

修改服务配置信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"service_name": "moVpcService3","config": {"support_regions": ["12321","PUDS"],"maintenance_service": ["vpn","VDC"],"token_ignore_paths_regex": "sdfsd","auth_ignore_paths_regex": "\\\\\\","session_touch_ignor": null,"csrf_methods": ["get","PUT"]}}" -X PUT "https://{endpoint}/silvan/rest/v1.0/service-config/{service_name}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /silvan/rest/v1.0/service-config/{{service_name}}`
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
  --service_name
    required    string    body    服务名，与service中的name对应。由不带<、>的字符组成，长度范围1~255
  --config.auth_ignore_paths_regex
    optional    string    body    不需要做认证的URI正则表达式，长度范围0~2048
  --config.csrf_ignore_paths_regex
    optional    string    body    不需要csrf校验的URI正则表达式，长度范围0~2048
  --config.csrf_methods.[N]
    optional    array<string>    body    CSRF校验的方法。
  --config.extend_param
    optional    string    body    扩展字段。存放云服务配置参数，框架可以将此参数返回到页面,格式为JSON字符串，长度范围0~4096。
  --config.maintenance_service.[N]
    optional    array<string>    body    维护状态的服务列表。
  --config.session_touch_ignore
    optional    string    body    不影响会话过期的URI正则表达式，常用于定时接口，长度范围0~2048
  --config.support_regions.[N]
    optional    array<string>    body    服务支持的region列表，为空表示服务支持所有region。
  --config.token_ignore_paths_regex
    optional    string    body    不需要token鉴权的请求URI正则表达式，长度范围0~2048
  --region_id
    optional    string    body    region信息，由不带<、>的字符组成，长度范围1~50
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyServiceConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyServiceConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "auth_ignore_paths_regex": "value",
      "csrf_ignore_paths_regex": "value",
      "csrf_methods": [
        {}
      ],
      "extend_param": "value",
      "maintenance_service": [
        {}
      ],
      "session_touch_ignore": "value",
      "support_regions": [
        {}
      ],
      "token_ignore_paths_regex": "value"
    },
    "region_id": "value",
    "service_name": "value"
  },
  "path": {
    "service_name": "value"
  },
  "query": {
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyServiceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
