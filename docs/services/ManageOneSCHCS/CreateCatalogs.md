# CreateCatalogs

新增服务分类信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"seqId": 2,"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X POST "https://{endpoint}/silvan/rest/v1.0/catalogs"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/catalogs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    指定新增服务分类信息语言中文zh-cn英文en-us
  --css
    required    string    body    服务分类css，由不带<、>、'、 "的字符组成，长度范围1~100
  --id
    required    integer    body    服务分类Id
  --locale
    required    string    body    服务分类语言，中文为“zh-cn”，英文为“en-us”
  --name
    required    string    body    服务分类名称，由不带<、>、'、 "的字符组成，长度范围1~100
  --order
    required    integer    body    服务分类顺序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateCatalogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateCatalogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "css": "value",
    "id": 1,
    "locale": "value",
    "name": "value",
    "order": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success",
  "seqId": 101
}
```

## 常见错误码

该云服务暂无内置错误码数据。
