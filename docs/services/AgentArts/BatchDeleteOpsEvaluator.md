# BatchDeleteOpsEvaluator

该接口用于通过评估器ID列表批量移除不再使用的评估工具定义，
适用场景：
- 冗余清理：定期移除测试阶段产生的临时评估器或已过时的评价准则，保持评估器仓库的整洁。
- 评价体系更迭：当业务评测标准发生重大调整，需要彻底废弃并清理旧版评估逻辑时使用。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluators`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --evaluator_ids.[N]
    optional    array<string>    body    **参数解释：**
    待批量删除的评估器唯一标识符列表。
    **约束限制：**
    数组长度0到10000。
    **取值范围：**
    每个ID为长度不超过 100 字符的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts BatchDeleteOpsEvaluator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsEvaluator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "evaluator_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts BatchDeleteOpsEvaluator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
