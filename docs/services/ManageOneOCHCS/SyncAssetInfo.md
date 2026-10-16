# SyncAssetInfo

系统版本信息同步漏洞感知接口。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v2/system-version-infos/synchronize`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pageNo
    optional    integer    query    分页索引(当前页码), 从1开始，默认为1
  --pageSize
    optional    integer    query    分页大小，默认为20
```

## 请求示例

```bash
hcloud ManageOneOCHCS SyncAssetInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_list": [
    {
      "assetAddr": "192.168.0.0",
      "assetIdent": "09660fde-10e8-4505-8433-d823c7ab6f0d",
      "assetName": "linux-host1",
      "productName": "vUGW",
      "productPatchVersion": [
        "V100R018C00SPC101"
      ],
      "productVersion": "V100R018C00",
      "sub_product_list": [
        {
          "productName": " PlatForm1",
          "productPatchVersion": [
            "V100R017C10SPC101",
            "V100R017C10SPC101"
          ],
          "productVersion": "V100R017C10"
        }
      ]
    },
    {
      "assetAddr": "192.168.0.0",
      "assetIdent": "09660fde-11e8-4505-8433-d823c7ab6f0d",
      "assetName": "linux-host2",
      "productName": "vUSN",
      "productPatchVersion": [
        "V100R018C00SPC101"
      ],
      "productVersion": "V100R018C00"
    }
  ],
  "result_code": "200",
  "totalNum": "2"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
