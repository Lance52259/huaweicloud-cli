# ListFrozenInfo

查询租户冻结信息的接口。

curl命令调用示例:
```
curl -ikv -H "Content-Type:application/json" "X-Auth-Token:$token" -X GET "https://{endpoint}/rest/cbc/cbccustmgrservice/v1/customer/frozen?customerId=b31a2d3cc658437ea8b98aa8a10e8f91"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cbc/cbccustmgrservice/v1/customer/frozen`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言选项，zh-cn或者en-us。默认为英文。
  --customerId
    required    string    query    租户id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListFrozenInfo --cli-profile=profileName --customerId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "frozenInfos": [
    {
      "operatorId": "system",
      "priority": "30",
      "reason": "欠费冻结",
      "status": 1,
      "statusMsg": "[ { \"msgType\": \"POP\", \"msgContent\": \"Your account has been restricted and cannot purchase cloud services.\", \"title\": \"Submitting a work order\", \"href\": \"https://XXX\" } ]",
      "type": 3,
      "updateTime": "2024-07-04T09:13:59Z"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
