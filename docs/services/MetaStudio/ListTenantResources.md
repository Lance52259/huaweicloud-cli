# ListTenantResources

查看租户资源列表。
 > 按需套餐包用量本接口无法查询，需要调用CBC接口查询，详见[按需套餐包用量查询](https://cbc.huaweicloud.com/bm/support/api-apidt/CBCInterface_0001239.html)和[查询资源包信息](https://cbc.huaweicloud.com/bm/support/api-apidt/CBCInterface_0000511.html)。
> 各种资源的计费方式请参考[计费说明](https://support.huaweicloud.com/productdesc-metastudio/metastudio_01_0006.html)。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenants/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --resource_source
    required    string    query    资源来源,可填多个
    例如:PURCHASED,ADMIN_ALLOCATED,将返回商用资源与管理员分配资源。
    * PURCHASED: 用户购买的资源
    * SP_ALLOCATED: SP分配的资源
    * ADMIN_ALLOCATED: 系统管理员分配的资源
  --business
    optional    string    query    业务类型。可填多个，用","分隔。
    * VOICE_CLONE：声音制作
    * SYNTHETICS_SOUND：声音合成
    * ASSET_MANAGER：资产管理
    * MODELING_2D：形象制作
    * LIVE_2D：分身数字人视频直播
    * VIDEO_2D：分身数字人视频制作
    * CHAT_2D：分身数字人智能交互
    * BUSINESS_CARD_2D：分身数字人名片
    * PICTURE_2D：照片数字人视频
    * MODELING_3D：3D照片建模
    * VDS_3D：3D视觉驱动
    * TTSA_3D：3D语音驱动
    * FLEXUS_2D：FLEXUS版本资源
  --charging_mode
    optional    string    query    计费类型。 
    * PERIODIC: 包周期 
    * ONE_TIME：一次性 
    * ON_DEMAND：按需 计费模式。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --order_id
    optional    string    query    订单id。
  --resource
    optional    string    query    资源类型。可填多个，用","分隔。详见[资源类型](metastudio_02_0042.xml)。
  --resource_expire_end_time
    optional    string    query    资源过期时间段 结束时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  --resource_expire_start_time
    optional    string    query    资源过期时间段 开始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  --resource_id
    optional    string    query    资源id。
  --status
    optional    integer    query    资源状态。
  --sub_resource
    optional    string    query    子资源类型。当前只有flexus套餐包存在该字段
    * voice_clone_flexus: 语音克隆Flexus版
    * modeling_count_2d_model_flexus: 分身数字人形象制作Flexus版
    * video_time_flexus_2d_model: 分身数字人Flexus版本视频制作
```

## 请求示例

1. 执行 `hcloud MetaStudio ListTenantResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListTenantResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "business": "value",
    "charging_mode": "value",
    "limit": 1,
    "offset": 1,
    "order_id": "value",
    "resource": "value",
    "resource_expire_end_time": "value",
    "resource_expire_start_time": "value",
    "resource_id": "value",
    "resource_source": "value",
    "status": 1,
    "sub_resource": "value"
  }
}
```

```bash
hcloud MetaStudio ListTenantResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].order_id
    string    cloudServiceId的订单id。
    云服务购买清单等场景必填（purchaseMode取值为3、4），每个CloudService生成一个订单；此场景如果为空，则报错。
    其他场景，为空。
  resources.[N].bound_asset.asset_id
    string    资产ID。
  resources.[N].bound_asset.asset_name
    string    资产名称。从资产库查询的资产名称
  resources.[N].resource_expire_time
    string    资源截止时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  resources.[N].resource_type
    string    资源类型。详见[资源类型](metastudio_02_0042.xml)。
  resources.[N].business_type
    string    业务类型。
    * VOICE_CLONE：声音制作
    * SYNTHETICS_SOUND：声音合成
    * ASSET_MANAGER：资产管理
    * MODELING_2D：形象制作
    * LIVE_2D：分身数字人视频直播
    * VIDEO_2D：分身数字人视频制作
    * CHAT_2D：分身数字人智能交互
    * BUSINESS_CARD_2D：分身数字人名片
    * PICTURE_2D：照片数字人视频
    * MODELING_3D：3D照片建模
    * VDS_3D：3D视觉驱动
    * TTSA_3D：3D语音驱动
    * FLEXUS_2D：flexus版本资源
  resources.[N].sub_resource_type
    string    子资源类型。当前只有flexus套餐包存在该字段
    * voice_clone_flexus: 语音克隆Flexus版
    * modeling_count_2d_model_flexus: 分身数字人形象制作Flexus版
    * video_time_flexus_2d_model: 分身数字人Flexus版本视频制作
  resources.[N].is_sub_resource
    boolean    是否子资源。子资源描述的是子资源的数量和单位
  resources.[N].charging_mode
    string    计费类型。
    * PERIODIC: 包周期
    * ONE_TIME：一次性
    * ON_DEMAND：按需
  resources.[N].resource_source
    string    资源来源。
    * PURCHASED: 购买
    * SP_ALLOCATED：SP分配
    * ADMIN_ALLOCATED：系统管理员分配
  resources.[N].amount
    number    总量
  resources.[N].usage
    number    使用量
  resources.[N].status
    integer    资源状态 0:正常 1:冻结
  resources.[N].unit
    string    单位。
    * NUM：个数(形象/声音)
    * MIN：分钟（视频制作）
    * HOUR：小时 （直播）
    * CHANNEL：路（直播/交互）
    * GB：GB(资产管理)
    * MILLION_WORDS：百万字
    * TEN_THOUSAND_WORDS：万字
    * TIME：次
  count
    number    资源总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "amount": 1,
      "business_type": "LIVE_2D",
      "charging_mode": "ONE_TIME",
      "order_id": "ed4553db2cf949fca7eeb327a276bdbd",
      "resource_expire_time": "2021-01-10T08:43:17Z",
      "resource_id": "f488337c31c8e4622f1590735b134c65",
      "resource_type": "Interaction.basic.channel",
      "unit": "CHANNEL"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
