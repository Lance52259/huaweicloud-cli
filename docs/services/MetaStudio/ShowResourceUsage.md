# ShowResourceUsage

查询租户一次性和包周期（包年/包月）资源用量信息。
> 按需套餐包用量本接口无法查询，需要调用CBC接口查询，详见[按需套餐包用量查询](https://cbc.huaweicloud.com/bm/support/api-apidt/CBCInterface_0001239.html)和[查询资源包信息](https://cbc.huaweicloud.com/bm/support/api-apidt/CBCInterface_0000511.html)。
> 各种资源的计费方式请参考[计费说明](https://support.huaweicloud.com/productdesc-metastudio/metastudio_01_0006.html)。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenants/resources-usage`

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
  --resource
    optional    string    query    资源类型。可填多个，用","分隔。详见[资源类型](metastudio_02_0042.xml)。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowResourceUsage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowResourceUsage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "business": "value",
    "resource": "value"
  }
}
```

```bash
hcloud MetaStudio ShowResourceUsage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
    * FLEXUS_2D：FLEXUS版本资源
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "amount": 6000,
      "charging_mode": "ONE_TIME",
      "resource_type": "video",
      "unit": "MIN",
      "usage": 100.5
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
