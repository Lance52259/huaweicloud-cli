# ShowClusterStorageExpandRange

此接口可用于查看磁盘扩容操作时支持的扩容范围。
**约束限制**：
磁盘扩容功能仅8.1.1.203及以上版本支持，并且创建集群规格需要为云数仓SSD云盘或实时数仓类型。
按需+折扣套餐包消费模式下，存储扩容后超出折扣套餐包部分将按需收费。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/storage-expand-range`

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
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowClusterStorageExpandRange --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  min_size
    integer    **参数解释**：
    扩容后单节点磁盘最小值（单位GB）。
    **取值范围**：
    不涉及。
  max_size
    integer    **参数解释**：
    扩容后单节点磁盘最大值（单位GB）。
    **取值范围**：
    不涉及。
  current_size
    integer    **参数解释**：
    磁盘当前值（单位GB）。
    **取值范围**：
    不涉及。
  step
    integer    **参数解释**：
    磁盘步长大小（单位GB）。比如当前单节点磁盘20GB，步长为20，则扩容后单节点磁盘大小至少为40GB。
    **取值范围**：
    大于等于10。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_size": 20,
  "max_size": 2000,
  "min_size": 20,
  "step": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
