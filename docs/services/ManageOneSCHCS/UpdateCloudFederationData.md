# UpdateCloudFederationData

851版本云联邦数据升级。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST
"https://{endpoint}/rest/vdc/v3.2/federation-hcs/upgrade"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.2/federation-hcs/upgrade`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    optional    string    query    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
```

## 请求示例

```bash
hcloud ManageOneSCHCS UpdateCloudFederationData --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
