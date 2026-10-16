# CountTenantResources

统计指定时间段内即将过期的包周期与一次性资源数量。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenants/resources-count`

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
    optional    string    query    业务类型。可填多个用","分隔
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
  --resource_expire_end_time
    optional    string    query    资源过期时间段 结束时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  --resource_expire_start_time
    optional    string    query    资源过期时间段 开始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
```

## 请求示例

1. 执行 `hcloud MetaStudio CountTenantResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CountTenantResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "business": "value",
    "resource_expire_end_time": "value",
    "resource_expire_start_time": "value"
  }
}
```

```bash
hcloud MetaStudio CountTenantResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources_count.[N].business_type
    string    业务类型。可填多个，用","分隔。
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
  resources_count.[N].count
    number    资源总数。
  resources_count.[N].charging_mode
    string    计费类型。
    * PERIODIC: 包周期
    * ONE_TIME：一次性
    * ON_DEMAND：按需
  resources_count.[N].resource_source
    string    资源来源。
    * PURCHASED: 购买
    * SP_ALLOCATED：SP分配
    * ADMIN_ALLOCATED：系统管理员分配
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources_count": [
    {
      "business_type": "LIVE_2D",
      "charging_mode": "ONE_TIME",
      "count": 1,
      "resource_source": "SP_ALLOCATED"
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
