# ListOpsModelTuningTaskProducts

本接口用于检索任务成功结束后生成的全部模型产物（Checkpoints/最终模型文件），包含产物的唯一标识、版本号及存储位置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/model-tuning-tasks/{{task_id}}/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    模型优化任务ID，标识任务的唯一标识符。获取方法请参考查询模型优化任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    32位ID字符串。
    
    **默认取值：**
    无
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --name
    optional    string    query    **参数解释：**
    产物名称，用于根据产物名称关键词筛选。
    
    **约束限制：**
    选填参数，支持模糊匹配。
    
    **取值范围：**
    合法的产物名称字符串。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsModelTuningTaskProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsModelTuningTaskProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud AgentArts ListOpsModelTuningTaskProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足条件的产物记录总数，用于计算分页总页数，单位：条。
    
    **取值范围：**
    大于等于0的整数。
  products.[N].id
    string    **参数解释：**
    产物ID，标识模型产物的唯一ID。
    
    **取值范围：**
    唯一标识符字符串。
  products.[N].name
    string    **参数解释：**
    产物名称。
    
    **取值范围：**
    产物名称字符串。
  products.[N].epoch
    integer    **参数解释：**
    训练轮数，生成该产物时模型已完成训练的轮数，单位：轮。
    
    **取值范围：**
    大于等于0的整数。
  products.[N].step
    integer    **参数解释：**
    训练步数，生成该产物时模型已完成训练的步，单位：步。
    
    **取值范围：**
    大于等于0的整数。
  products.[N].reward_value
    number    **参数解释：**
    奖励值，该产物模型在评估时的得分。
    
    **取值范围：**
    0-1的浮点数。
  products.[N].eval_reward_value
    number    **参数解释：**
    在该步数下计算得出验证集上的奖励值，反映模型生成结果的质量。
    
    **取值范围：**
    浮点数。
  products.[N].response_length
    number    **参数解释：**
    平均响应长度，模型生成内容的平均Token数，单位：Token。
    
    **取值范围：**
    大于等于0的整数。
  products.[N].url
    string    **参数解释：**
    产物地址（如OBS路径）。
    
    **取值范围：**
    不涉及
  products.[N].created_at
    integer    **参数解释：**
    创建时间。
    
    **取值范围：**
    13位毫秒级时间戳。
  products.[N].status
    string    **参数解释：**
    产物文件上传状态。
    
    **取值范围：**
    uploading上传中，uploaded已上传，failed上传失败。
  products.[N].fail_reason
    string    **参数解释：**
    产物转存错误信息。
    
    **取值范围：**
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "created_at": 1774957825,
      "epoch": 1,
      "id": "xxx",
      "name": "epoch1step10",
      "step": 10,
      "url": "obs://data/output/epoch1step10.ckpt"
    }
  ],
  "total": 5
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
