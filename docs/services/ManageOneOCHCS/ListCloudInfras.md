# ListCloudInfras

查询所有的资源池列表。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/cloud-infras`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_query_switch
    optional    boolean    query    是否查询资源池属性
  --name
    optional    string    query    根据资源池名字过滤，长度范围0~128字符。
  --region_id
    optional    string    query    Region ID，长度范围0~32字符。
  --status
    optional    string    query    根据资源池状态过滤，资源池状态有以下四种，init未接入，normal正常，abnormal异常，deprecated失效。
  --type
    optional    string    query    根据资源池类型过滤，类型有：NFVI，VMWARE，FUSION_CLOUD，HWS，VRM，Power-VM，Hyper-V和CRS。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListCloudInfras --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListCloudInfras --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "is_query_switch": true,
    "name": "value",
    "region_id": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListCloudInfras --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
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
    },
    {
      "access_status": "connected",
      "available_zones": null,
      "cloud_infra_attrs": {
        "records": [
          {
            "cloudInfraId": "NFVI_xian-alpha-1",
            "key": "ECSNetworkAdvancedCapability",
            "value": "True"
          },
          {
            "cloudInfraId": "NFVI_xian-alpha-1",
            "key": "networkWithoutSubnet",
            "value": "True"
          }
        ]
      },
      "create_time": "2018-02-03 03:47:25",
      "description": null,
      "id": "NFVI_xian-alpha-1",
      "name": "NFVI_xian-alpha-1",
      "region_id": "xian-alpha-1",
      "region_locales": "{\"zh_cn\":\"alpha-1\",\"en_us\":\"xian-alpha-1\"}",
      "region_name": "xian-alpha-1",
      "status": "normal",
      "type": "NFVI",
      "version": "V100R006C10"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
