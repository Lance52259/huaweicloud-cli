# ListTenantRegion

查询VDC支持的区域和资源池。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.1/vdcs/{vdc_id}/regions"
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
- 请求方式：`GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --region_id
    optional    string    query    地域ID，长度在1-32位，包含数字字母中划线。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListTenantRegion --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "region_num": 1,
  "regions": [
    {
      "action": null,
      "cloud_infras": [
        {
          "available_zones": [
            {
              "az_id": "fsp168.type2",
              "cloud_infra_id": "NFVI_cn-region-5",
              "extend_param": "",
              "name": "fsp168.type2",
              "quotas": [],
              "status": "normal",
              "type": "xxxx"
            }
          ],
          "cloud_infra_id": "NFVI_cn-region-5",
          "name": "OpenStack_cn-region-5",
          "quotas": [],
          "status": "normal",
          "type": "NFVI"
        }
      ],
      "name": "{\"zh_cn\":\"cn - region - 5 \",\" en_us  \":\" cn - region - 5  \"}",
      "region_id": "cn-region-5",
      "status": "normal",
      "type": "private_cloud"
    }
  ],
  "vdc_id": "dbd716e0-fadd-4852-9a3d-5c307a709727"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
