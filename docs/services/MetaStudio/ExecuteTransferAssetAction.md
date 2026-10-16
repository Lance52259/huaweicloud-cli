# ExecuteTransferAssetAction

转移资产任务控制

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-assets-action/transfers/{{job_id}}/{{action}}`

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
  --action
    required    string    path    控制。
    cancel：取消资产转移，仅转移发起方可调用。
    accept：接受资产转移，仅转移接受方可调用。
    accept_confirm：确认接受资产转移，仅转移接受方可调用，仅需要计费的转移需再次确认。
    reject: 拒绝资产转移，仅转移接受方可调用。
  --job_id
    required    string    path    任务ID。
  --reason
    optional    string    body    拒绝理由
```

## 请求示例

1. 执行 `hcloud MetaStudio ExecuteTransferAssetAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ExecuteTransferAssetAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "reason": "value"
  },
  "path": {
    "action": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ExecuteTransferAssetAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accept_respone.is_need_billing
    boolean    资产转移时，是否需要从接收方扣减资源（产生计费话单)
  accept_respone.required_resources.[N].resource_type
    string    资源类型。
    当前支持的形象资源类型如下：
    * 2D_DIGITAL_HUMAN_BASIC：形象制作基础版
    * 2D_DIGITAL_HUMAN_ADVANCED：形象制作高级版
    * 2D_DIGITAL_HUMAN_FLEXUS：形象制作FLEXUS版
    
    当前支持的声音资源类型如下：
    * VOICE_BASIC: 声音制作基础版
    * VOICE_MIDDLE: 声音制作进阶版
    * VOICE_ADVANCE：声音制作高级版
    * VOICE_THIRD_PARTY：声音制作第三方出门问问
    * VOICE_THIRD_PARTY_LJZN: 声音制作第三方逻辑智能
    * VOICE_FLEXUS: 声音制作Flexus版资源
  accept_respone.required_resources.[N].resource_nums
    integer    资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accept_respone": {
    "is_need_billing": true,
    "required_resources": [
      {
        "resource_nums": 0,
        "resource_type": "2D_DIGITAL_HUMAN_BASIC"
      }
    ]
  }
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
