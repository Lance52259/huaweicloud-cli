# ModifyHtmlTemplate

修改htmlTemplate

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"content": "content","content_type": "text/html","service": "test5","paths": ["","/","/index.html"],"render_data":{"sdf":"sdf"},"content_md5": "d72ea9772f8dd60c9629eccfb8dbb5b1", "region_id": "regionid"}" -X PATCH "https://{endpoint}/silvan/rest/v1.0/html-templates/e5c9831cd3294eeda5ba3dd1a0460921"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PATCH /silvan/rest/v1.0/html-templates/{{resource_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    html-template id。最大长度为36个字符。
  --content
    required    string    body    index.html内容,长度范围是1~65536个字符
  --service
    required    string    body    服务名，与service中的name对应。由不包含“<”、“>”的字符组成，长度范围1~255。
  --content_md5
    optional    string    body    内容加密，md5格式内容，非“<”、“>”的字符组成,长度范围是0~32个字符。
  --content_type
    optional    string    body    index.html页面，接收类型，非“<”、“>”的字符组成，长度范围是0~1024个字符。
  --paths.[N]
    optional    array<string>    body    匹配路径path数组，非“<”、“>”的字符组成，长度范围是0~1024个字符。
  --region_id
    optional    string    body    region_id，非“<”、“>”的字符组成,长度范围是0~50个字符
  --render_data.{*}
    optional    string    body    键值对，保存index.html中参数化的键和值，非“<”、“>”的字符组成，长度范围是0~1024个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyHtmlTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyHtmlTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "value",
    "content_md5": "value",
    "content_type": "value",
    "paths": [
      {}
    ],
    "region_id": "value",
    "render_data": {
      "{*}": "value"
    },
    "service": "value"
  },
  "path": {
    "resource_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyHtmlTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resourceId": "e5c9831cd3294eeda5ba3dd1a0460921"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
