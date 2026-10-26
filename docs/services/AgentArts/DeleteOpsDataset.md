# DeleteOpsDataset

该接口用于通过指定评测集ID彻底删除评测集中的所有的数据条目、Schema定义和历史版本。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/datasets/{{dataset_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsDataset --cli-profile=profileName --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
