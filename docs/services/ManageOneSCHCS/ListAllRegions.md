# ListAllRegions

'查询所有region'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/regions"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/regions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --Frame-Domain-Type
    optional    string    header    OB信息，可为空，添该header时，按OB查询，不建议添加该header
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn，默认为zh-cn
  --regionType
    optional    string    query    查询接入的区域类型
  --version
    optional    string    query    当前请求版本信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAllRegions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAllRegions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "regionType": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAllRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "regions": [
    {
      "active": true,
      "created": "2016-02-03 21:26:27",
      "deployType": "master",
      "domainType": "MX",
      "id": "cn-suzhou-1",
      "lastModified": "2016-02-03 21:26:27",
      "locale": "en-us",
      "name": "CN Suzhou 1",
      "seqId": 3,
      "type": "public"
    },
    {
      "active": true,
      "created": "2016-03-01 14:40:13",
      "deployType": "slave",
      "domainType": "CL",
      "id": "cn-shenzhen-1",
      "lastModified": "2016-03-01 14:40:13",
      "locale": "en-us",
      "name": "CN Shenzhen 1",
      "seqId": 9,
      "type": "public"
    }
  ],
  "total": 8
}
```

## 常见错误码

该云服务暂无内置错误码数据。
