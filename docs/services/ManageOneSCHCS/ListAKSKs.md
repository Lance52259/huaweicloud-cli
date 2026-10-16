# ListAKSKs

查询当前用户的AK/SK。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/v3.0/aks/2ab7110a69b24b91861264b62ab36e23"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/v3.0/aks/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    生成Ak/SK用户的user id。长度：1到36个字符。
  --query_all
    optional    boolean    query    是否查询所有，默认为false。
  --region_id
    optional    string    query    查询指定region的AK SK。当参数query_all为true时不能指定region，该参数不可用。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListAKSKs --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credentials": [
    {
      "access": "",
      "active": "Active",
      "create_time": "2016-08-19T06:22:23.838761Z",
      "down_times": 0,
      "expires_at": "2016-08-19T06:32:23.838761Z",
      "finish": true,
      "id": "40fc2f31626496910303b57c603344afbad95eea8a898fed7f679927c2ce558f",
      "region_ids": [
        "region_id1",
        "region_id2"
      ],
      "user_id": "fbb3e886377b495ca778f4a3a937372d"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
