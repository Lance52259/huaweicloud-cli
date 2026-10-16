# ShowSummaryUsageData

获取周期内用户的资源使用情况概览

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-analysis-summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --business_type
    optional    string    query    业务类型
    * LIVE_2D：分身数字人视频直播
    * VIDEO_2D：分身数字人视频制作
  --resource_type
    optional    string    query    资源类型
    * video_time_2d_model：分身数字人视频制作
    * video_time_flexus_2d_model：分身数字人视频制作flexus版
  --unit
    optional    string    query    使用量的单位。
    * MIN：分钟
    * HOUR：小时
  --user_id
    optional    string    query    用户id(仅开启了子账号隔离功能的主账号携带才生效)
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowSummaryUsageData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowSummaryUsageData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "business_type": "value",
    "resource_type": "value",
    "unit": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud MetaStudio ShowSummaryUsageData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_type
    string    资源类型
  business_type
    string    业务类型
    * LIVE_2D：分身数字人视频直播
    * VIDEO_2D：分身数字人视频制作
  number
    integer    使用个数(视频制作的视频个数,直播的场次)
  usage
    number    使用量
  unit
    string    使用量的单位。
    * MIN：分钟
    * HOUR：小时
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "business_type": "VIDEO_2D",
  "number": 10,
  "resource_type": "video_time_2d_model",
  "unit": "MIN",
  "usage": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
