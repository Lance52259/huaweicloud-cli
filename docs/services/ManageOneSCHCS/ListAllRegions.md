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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS ListAllRegions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAllRegions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "regionType": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAllRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
