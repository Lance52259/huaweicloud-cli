# ModifyUriMapping

修改uri-mapping信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"service": "motaskcenterservice","uri": "/rest/task/v3.0/timerRequest/tasks","method": "GET|POST|PUT|DELETE ","var_pattern": "","mode": "FULL","target_serivce": "en-motaskcenterservice","target_protocol": "https","target_uri": "/rest/task/v3.0/timerRequest/tasks"}" -X PUT "https://{endpoint}/silvan/rest/v1.0/uri-mapping/e5c9831cd3294eeda5ba3dd1a0460921"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /silvan/rest/v1.0/uri-mapping/{{uri_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn。
  --uri_id
    required    string    path    uri-mapping信息的ID，最大长度为36个字符。
  --method
    required    string    body    请求方法，由不包含”<“、”>“的字符组成，长度范围1~50
  --service
    required    string    body    服务名，与service中的name对应。由单个*或字母字符、数字、“_”和“-”组成，长度范围是1~255个字符。
  --target_service
    required    string    body    目标服务。由单个*或字母字符、数字、“_”和“-”组成，长度范围是1~255个字符。
  --target_uri
    required    string    body    南向URI，不带“<”或“>”的字符组成，长度范围是1~512个字符。
  --uri
    required    string    body    北向URI。不带“<”或“>”的字符组成，长度范围是1~512个字符。
  --mode
    optional    string    body    URI匹配方式，包括全匹配：FULL，最长匹配：SWA.默认为FULL。
  --region_id
    optional    string    body    所属区域，由不包含”<“、”>“的字符组成，长度范围1~50
  --target_protocol
    optional    string    body    向region service转发请求时的HTTP协议(http/https)。
  --var_pattern
    optional    string    body    模式，不带“<”或“>”的字符组成，长度范围是0~255个字符。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyUriMapping --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyUriMapping --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "method": "value",
    "mode": "value",
    "region_id": "value",
    "service": "value",
    "target_protocol": "value",
    "target_service": "value",
    "target_uri": "value",
    "uri": "value",
    "var_pattern": "value"
  },
  "path": {
    "uri_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyUriMapping --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
