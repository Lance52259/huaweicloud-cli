# DeleteBatchCreateRecordSetsTask

删除批量创建记录集任务。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/zones/{{zone_id}}/recordsets/batch-create-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS DeleteBatchCreateRecordSetsTask --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
