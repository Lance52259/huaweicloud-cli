# ListLinks

查询已经注册的服务链接信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/links"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/links`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Frame-Domain-Type
    optional    string    header    OB信息，可为空，添该header时，按OB查询，不建议添加该header
  --X-Language
    optional    string    header    指定语言，默认为zh-cn
  --key
    optional    string    query    链接关键字
  --mode
    optional    string    query    当添加条件mode=all时，查询全量links，否则进行去重
  --region
    optional    string    query    查询当前region下的link
  --type
    optional    string    query    链接类型
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListLinks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListLinks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "key": "value",
    "mode": "value",
    "region": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": [
    {
      "domainType": "TSI",
      "href": "https://{endpoint}",
      "iconName": "message",
      "key": "message_list",
      "regionId": "ap-sg",
      "seqId": "1454754124512",
      "text": "Message List",
      "type": "message_center"
    },
    {
      "domainType": "BR",
      "href": "https://{endpoint}/usercenter",
      "iconName": "text",
      "key": "user_center",
      "regionId": "ap-sg",
      "seqId": "4671751145141",
      "text": "text",
      "type": "common"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
