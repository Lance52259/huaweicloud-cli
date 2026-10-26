# CreateLinks

新增服务链接信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"key": "message_list","text": "消息列表", "iconName": "message","href": "https://{endpoint}","type": "message_center","domainType": "TSI" }" -X POST "https://{endpoint}/silvan/rest/v1.0/links"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/links`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --Frame-Domain-Type
    optional    string    header    OB信息，可为空，添该header时，按OB查询，不建议添加该header
  --X-Language
    optional    string    header    指定语言，默认为zh-cn
  --href
    required    string    body    链接地址，合法的url或域名
  --key
    required    string    body    链接关键字，由不包含“<”、“>”的字符组成，长度范围1~50
  --text
    required    string    body    链接内容，由不包含“<”、“>”的字符组成，长度范围1~255
  --type
    required    string    body    链接类型，由不包含“<”、“>”的字符组成，长度范围1~50
  --domainType
    optional    string    body    OB标识，由不包含“<”、“>”的字符组成，长度范围0~100
  --iconName
    optional    string    body    链接按钮名称，由不包含“<”、“>”的字符组成，长度范围0~255
  --regionId
    optional    string    body    当前link所在的region值，由不包含“<”、“>”的字符组成，长度范围1~50
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateLinks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateLinks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domainType": "value",
    "href": "value",
    "iconName": "value",
    "key": "value",
    "regionId": "value",
    "text": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success",
  "seqId": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
