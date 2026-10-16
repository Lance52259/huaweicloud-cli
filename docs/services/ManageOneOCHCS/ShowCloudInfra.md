# ShowCloudInfra

查询云资源池详情信息，包括：版本号，是否支持安全组，同一网络是否支持多网卡，资源池属性配置信息。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/cloud-infras/{{cloud_infra_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_infra_id
    required    string    path    云资源池ID，长度范围0~64字符。
  --access_status
    optional    string    query    云资源池接入状态，有以下四种状态，init，connected，deprecated，deleted；取值为init时，为第一次接入查询，第一次接入需要从FusionSphere OpenStack进行查询。
  --is_query_switch
    optional    boolean    query    是否查询资源池属性
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCloudInfra --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_status": "connected",
  "available_zones": null,
  "cloud_infra_attrs": {
    "records": [
      {
        "cloudInfraId": "NFVI_xian-alpha-2",
        "key": "router",
        "value": "True"
      },
      {
        "cloudInfraId": "NFVI_xian-alpha-2",
        "key": "snat",
        "value": "True"
      },
      {
        "cloudInfraId": "NFVI_xian-alpha-2",
        "key": "allowDuplicateNetworks",
        "value": "False"
      }
    ]
  },
  "create_time": "2018-02-03 03:49:07",
  "description": null,
  "id": "NFVI_xian-alpha-2",
  "name": "NFVI_xian-alpha-2",
  "region_id": "xian-alpha-2",
  "region_locales": "{\"zh_cn\":\"alpha-2\",\"en_us\":\"xian-alpha-2\"}",
  "region_name": "xian-alpha-2",
  "status": "normal",
  "type": "NFVI",
  "version": "V100R006C10"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
