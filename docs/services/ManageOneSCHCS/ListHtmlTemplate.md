# ListHtmlTemplate

查询所有html-template

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/html-templates"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/html-templates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    按语言查询服务分类信息，无此参数则查询所有语言的服务分类信息，中文zh-cn英文en-us。
  --service
    optional    string    query    按照源服务名查询。由单个*或字母字符、数字、“_”和“-”组成，长度范围是1~255个字符。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListHtmlTemplate --cli-profile=profileName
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
      "content": "content",
      "content_md5": "d72ea9772f8dd60c9629eccfb8dbb5b1",
      "content_type": "text/html",
      "paths": [
        "",
        "/",
        "/index.html"
      ],
      "region_id": "regionid",
      "render_data": {
        "sdf": "sdf"
      },
      "resource_id": "e5c9831cd3294eeda5ba3dd1a0460921",
      "service": "test5"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
