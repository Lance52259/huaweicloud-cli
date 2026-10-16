# CheckClusterShrink

缩容前检查，确保缩容前、缩容后均满足正常操作要求。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/shrink-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --check_item
    required    string    query    **参数解释**：
    检查项，取值当前仅包含3种。
    **约束限制**：
    不涉及。
    **取值范围**：
    - guc：检查当前guc参数是否满足缩容条件。
    - schema：检查所有schema下有无影响缩容的表。
    - disk：检查缩容后磁盘容量是否满足要求。
    
    **默认取值**：
    不涉及。
  --shrink_count
    required    integer    query    **参数解释**：
    待缩容节点数。
    **约束限制**：
    不涉及。
    **取值范围**：
    最小值为3，最大值为当前节点总数减3。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS CheckClusterShrink --cli-profile=profileName --project_id=value --cluster_id=value --check_item=value --shrink_count=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_passed
    boolean    **参数解释**：
    检查是否通过。如不通过，需要调整缩容节点数重试，或者是当前集群就不满足缩容前置条件。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_passed": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
