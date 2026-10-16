# ShowVoiceTrainingQuotas

查询声音训练资源。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

```bash
hcloud MetaStudio ShowVoiceTrainingQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    声音模型训练资源总条数。
  resource_available_nums.flexus
    integer    flexus版资源数。
  resource_available_nums.basic
    integer    基础版资源数。
  resource_available_nums.middle
    integer    进阶版资源数。
  resource_available_nums.middle_on_demand
    integer    进阶测试版资源数。
  resource_available_nums.advance
    integer    高级版资源数。
  resource_available_nums.third_party_cmww
    integer    出门问问资源数。
  resources.[N].operation_type
    string    资源操作类型。
    * ADD: 新增资源
    * UPDATE：更新资源
    * FREEZE：停用资源
    * UNFREEZE：启用资源
    * REBIND: 重新绑定资源
  resources.[N].resource_source
    string    资源来源。
    * PURCHASED: 购买
    * SP_ALLOCATED：SP分配
    * ADMIN_ALLOCATED：系统管理员分配
    > * 开通按需；购买按需套餐包、一次性资源、包周期等都属于PURCHASED。
  resources.[N].asset_id
    string    资产ID。
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_nums
    integer    资源数量。声音模型训练个数。
  resources.[N].resource_available_nums
    integer    可用资源数量。可用声音模型训练个数。
  resources.[N].resource_type
    string    资源类型。
    * BASIC: 基础版
    * MIDDLE: 进阶版
    * ADVANCE：高级版
    * THIRD_PARTY：第三方出门问问
    * THIRD_PARTY_LJZN: 第三方逻辑智能
    * TTS_CMWW：TTS资源
    * TTS_LJZN: 逻辑智能TTS资源
    * FLEXUS: Flexus版资源
  resources.[N].charge_mode
    string    资源计费类型。
    * ON_DEMAND:按需计费，目前只有进阶版声音，最多制作三个任务
    * PERIODIC: 包周期
    * ONE_TIME：一次性计费
    > * 一次性计费包括：租户订购的一次性资源，SP管理员分配给租户的一次性资源。
  resources.[N].expire_time
    string    资源过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
  resources.[N].status
    integer    资源状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resource_available_nums": {
    "advance": 1,
    "basic": 1,
    "flexus": 1,
    "middle": 1,
    "middle_on_demand": 1,
    "third_party_cmww": 1
  },
  "resources": [
    {
      "asset_id": "string",
      "charge_mode": "ONE_TIME",
      "expire_time": "string",
      "operation_type": "ADD",
      "resource_available_nums": 0,
      "resource_id": "string",
      "resource_nums": 0,
      "resource_source": "PURCHASED",
      "resource_type": "BASIC",
      "status": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
