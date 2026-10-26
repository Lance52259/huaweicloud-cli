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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateRegion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
