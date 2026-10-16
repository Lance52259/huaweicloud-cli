# ListPapServices

查询云服务。

curl命令调用示例:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/{endpoint}/rest/vdc/v3.0/PAP/services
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
- 请求方式：`GET /rest/vdc/v3.0/PAP/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    domain标识，长度为1到36位。
  --status
    optional    string    query    状态。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListPapServices --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "displayName": {
        "en-us": "Distributed Cache Service",
        "zh-cn": "分布式缓存服务"
      },
      "id": "a70b466ed08642bda0eaf0a797ba32a5",
      "link": {
        "en-us": "https://xxx.example.com",
        "zh-cn": "https://xxx.example.com"
      },
      "name": "VPC25719",
      "scope": "AA",
      "status": "Enabled",
      "version": "1.0"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
