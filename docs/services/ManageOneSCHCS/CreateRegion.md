# CreateRegion

'向/silvan/rest/新注册region'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{'id':'cn-global-1','name':'cn-global-1'}" -X POST "https://{endpoint}/silvan/rest/v1.0/regions"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn，默认为zh-cn
  --id
    required    string    body    region id，由不包含“<”、“>”的字符组成，长度范围1~50
  --name
    required    string    body    region名称，由不包含“<”、“>”的字符组成，长度范围1~100
  --domainType
    optional    string    body    OB属性，可为空，由不包含“<”、“>”的字符组成，长度范围0~100
  --locale
    optional    string    body    region对应的语言信息，中文为'zh-cn'，英文为'en-us'，不传locale参数时从header中获取，如果都没有，默认为’zh-cn'
  --type
    optional    string    body    type=private时，region为私有；type=public时，region为公有
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateRegion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domainType": "value",
    "id": "value",
    "locale": "value",
    "name": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
