# ListTransferAssetJobs

资产转移任务列表

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-assets-action/transfers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --role
    optional    string    query    角色。 SENDER:发起方，RECEIVER：接收方。ALL全部
  --state
    optional    string    query    任务状态。多个状态使用英文逗号分隔。
    - PROCESSING: 处理过程中
    - ACCEPT： 接受
    - REJECT： 拒绝
    - CANCEL：取消
    - FAIL: 失败
  --transfer_type
    optional    string    query    任务类型。默认查询TRANSFER_OUT类型任务。
    - TRANSFER_OUT: 资产转出
    - TRANSFER_BACK： 资产转回
```

## 请求示例

1. 执行 `hcloud MetaStudio ListTransferAssetJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListTransferAssetJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "role": "value",
    "state": "value",
    "transfer_type": "value"
  }
}
```

```bash
hcloud MetaStudio ListTransferAssetJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    任务总数
  jobs.[N].job_id
    string    转移资产任务ID
  jobs.[N].transfer_type
    string    **参数解释**：
    转移类型。默认值是TRANSFER_OUT。
    **约束限制**：
    * 只有管理员或者开了资产转移白名单租户才有权限转出资产。
    * 普通租户有权限转回已接收成功的资产，转回给转移发起方。
    **取值范围**：
    * TRANSFER_OUT: 资产转出
    * TRANSFER_BACK：资产转回
  jobs.[N].transfer_assets.[N].asset_id
    string    资产ID。
  jobs.[N].transfer_assets.[N].asset_name
    string    资产名称。
  jobs.[N].transfer_assets.[N].asset_state
    string    资产状态。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK: 资产被冻结，资产不可用，不可查看文件。
    * WAITING_DELETE：资产将被下线
  jobs.[N].transfer_assets.[N].asset_type
    string    资产类型。
    公共资产类型：
    * VOICE_MODEL：音色模型（仅系统管理员可上传，普通租户仅可查询）
    * VIDEO：视频文件
    * IMAGE：图片文件
    * PPT：幻灯片文件
    * MUSIC: 音乐
    * AUDIO: 音频
    * COMMON_FILE：通用文件
    
    分身数字人资产：
    * HUMAN_MODEL_2D: 分身数字人模型
    * BUSINESS_CARD_TEMPLET: 数字人名片模板
  jobs.[N].transfer_assets.[N].block_reason_code
    string    冻结原因编号。
  jobs.[N].transfer_assets.[N].cover_url
    string    封面图片路径。
  jobs.[N].transfer_assets.[N].thumbnail_url
    string    缩略图路径。
  jobs.[N].state
    string    任务状态
    - PROCESSING: 处理过程中
    - ACCEPT： 接受
    - REJECT： 拒绝
    - CANCEL：取消
    - FAIL: 失败
  jobs.[N].src_project_id
    string    源用户ID
  jobs.[N].dest_project_id
    string    目标用户ID
  jobs.[N].memo
    string    备注信息
  jobs.[N].reason
    string    冻结/解冻原因。
  jobs.[N].start_time
    string    资产转移开始时间
  jobs.[N].finish_time
    string    资产转移完成时间
  jobs.[N].expire_time
    string    资产转移过期时间
  jobs.[N].is_need_billing
    boolean    资产转移时，是否需要从接收方扣减资源（产生计费话单）
  jobs.[N].error_info.error_code
    string    错误码。
  jobs.[N].error_info.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "jobs": [
    {
      "dest_project_id": "string",
      "error_info": {
        "error_code": "string",
        "error_msg": "string"
      },
      "expire_time": "string",
      "finish_time": "string",
      "is_need_billing": true,
      "job_id": "string",
      "memo": "string",
      "reason": "string",
      "src_project_id": "string",
      "start_time": "string",
      "state": "PROCESSING",
      "transfer_assets": [
        "string"
      ],
      "transfer_type": "TRANSFER_OUT"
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
