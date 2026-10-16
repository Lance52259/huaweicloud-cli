# ListCatalogs

查询已经注册的服务分类信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/catalogs"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/catalogs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    按语言查询服务分类信息，无此参数则查询所有语言的服务分类信息，中文zh-cn英文en-us
  --id
    optional    integer    query    服务分类Id可选，无此参数则查询所有服务分类
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListCatalogs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalogs": [
    {
      "css": "Network",
      "id": 3,
      "locale": "en-us",
      "name": "Network",
      "order": 1,
      "seqId": 4671751145141
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
