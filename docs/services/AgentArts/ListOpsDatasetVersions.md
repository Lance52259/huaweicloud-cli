# ListOpsDatasetVersions

接口用于通过分页方式查询指定数据集下所有已成功发布的历史版本记录，按发布时间倒序排列，为用户提供数据集变更历史。
适用场景：
- 版本回溯：查看数据集的发布历史，追踪数据集随时间演进的变更记录。
- 版本差异对比：获取不同版本的ID信息，以便后续调取详情接口进行内容或Schema的差异化分析。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --limit
    optional    integer    query    **参数解释：**
    每页返回的记录数量。用于控制单次查询结果集的大小。
    **约束限制：**
    数值范围在1到100之间。
    **取值范围：**
    1 到100。
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页查询时的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与`limit`配合实现翻页功能。
    **约束限制：**
    数值范围在0到10000之间。
    **取值范围：**
    0到10000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListOpsDatasetVersions --cli-profile=profileName --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    **参数解释：**
    版本的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  versions.[N].version
    string    **参数解释：**
    用户定义的版本号或标签名。
    **取值范围：**
    自定义字符串，如v1.0.0等。
  versions.[N].description
    string    **参数解释：**
    对该版本变更内容或用途的简要描述。
    **取值范围：**
    任意字符串。
  versions.[N].item_count
    integer    **参数解释：**
    该版本快照中包含的数据条目总数。
    **取值范围：**
    0到2147483647。
  versions.[N].created_at
    string    **参数解释：**
    版本的发布创建时间。
    **取值范围：**
    UTC时间格式字符串。
  total
    integer    **参数解释：**
    当前评测集下已发布版本的总记录数。
    **取值范围：**
    0到2147483647。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 5,
  "versions": [
    {
      "created_at": "2024-01-15T10:30:00Z",
      "description": "初始版本",
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "item_count": 100,
      "version": "v1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
