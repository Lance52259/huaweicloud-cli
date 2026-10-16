# DeleteUriMapping

删除uri-mapping信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X DELETE "https://{endpoint}/silvan/rest/v1.0/uri-mapping/e5c9831cd3294eeda5ba3dd1a0460921"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /silvan/rest/v1.0/uri-mapping/{{uri_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn。
  --uri_id
    required    string    path    uri-mapping信息ID。最大长度为36个字符。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteUriMapping --cli-profile=profileName --uri_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
