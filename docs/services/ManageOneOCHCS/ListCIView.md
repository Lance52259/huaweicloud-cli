# ListCIView

分页查询CI视图类型。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|30 次/分钟|
|TP50请求时延|2000 ms|
|TP99.9请求时延|3000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/views`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pageNo
    optional    integer    query    页码，1对应第一页。
  --pageSize
    optional    integer    query    页大小，与pageNo配合使用。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListCIView --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "attribute": [
        {
          "alias": "last_Modified",
          "attrName": "LAST_MODIFIED",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "useTime",
          "attrName": "USETIME",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "unuseTime",
          "attrName": "UNUSETIME",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "fixedIpAddress",
          "attrName": "FIXEDIPADDRESS",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "floatingIpAddress",
          "attrName": "FLOATINGIPADDRESS",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "projectId",
          "attrName": "PROJECTID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "resId",
          "attrName": "RESID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "nativeId",
          "attrName": "NATIVEID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "ownerId",
          "attrName": "OWNERID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "regionId",
          "attrName": "REGIONID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "floatingIpsId",
          "attrName": "FLOATINGIPSID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "regionName",
          "attrName": "REGIONNAME",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "status",
          "attrName": "STATUS",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "routerId",
          "attrName": "ROUTERID",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "portId",
          "attrName": "PORTID",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "networkId",
          "attrName": "NETWORKID",
          "containerAlias": "FLOATING"
        }
      ],
      "description": "1.0",
      "name": "CLOUD_FLOATING_IPS_VIEW",
      "source": []
    }
  ],
  "pageSize": 1,
  "totalNum": 2,
  "totalPageNo": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
