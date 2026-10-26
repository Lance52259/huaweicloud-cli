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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyUriMapping --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyUriMapping --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyUriMapping --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
