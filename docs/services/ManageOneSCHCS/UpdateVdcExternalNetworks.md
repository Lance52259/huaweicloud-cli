# UpdateVdcExternalNetworks

分配或取消分配租户的外部网络。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/vdcs/external-networks/05143f34-99a4-49c9-8c7a-eaac5880ad08"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/vdcs/external-networks/{{network_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --network_id
    required    string    path    外部网络ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --associateAction
    required    boolean    body    分配或取消分配，true表示分配，false表示取消分配。
  --cloudInfraId
    required    string    body    资源池ID，长度在1-64之间。
  --networkName
    required    string    body    网络名称，支持中文、英文、数字、中划线、下划线，长度在1-36位之间。
  --resource_id
    required    string    body    1 级 VDC ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --inherit
    optional    boolean    body    是否支持为租户下所有的资源空间分配外部网络，true表示支持，false表示不支持，默认为true。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateVdcExternalNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateVdcExternalNetworks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associateAction": true,
    "cloudInfraId": "value",
    "inherit": true,
    "networkName": "value",
    "resource_id": "value"
  },
  "path": {
    "network_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateVdcExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
