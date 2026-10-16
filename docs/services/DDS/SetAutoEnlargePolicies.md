# SetAutoEnlargePolicies

设置磁盘自动扩容策略。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/auto-enlarge-volume-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policies.[N].instance_id
    required    string    body    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --policies.[N].size
    optional    integer    body    **参数解释：**
    最大扩容上限，即当自动扩容达到上限后不再触发自动扩容。
    **约束限制：**
    实例规格小于8U时，自动扩容上限为5000GB；大于等于8U时，自动扩容上限为10000GB。
    **取值范围：**
    实例规格小于8U时，自动扩容上限为5000GB；大于等于8U时，自动扩容上限为10000GB。
    **默认取值：**
    5000。
  --policies.[N].step
    optional    integer    body    **参数解释：**
    扩容步长（s%），默认为10，支持输入10、15和20。当触发自动扩容的时候，自动扩容当前存储空间的s%（非10倍数向上取整。小数点后四舍五入，默认一次最小10G，账户余额不足时，会导致包年包月实例扩容失败）。
    **约束限制：**
    只支持输入10、15和20。
    **取值范围：**
    10、15和20。
    **默认取值：**
    10。
  --policies.[N].threshold
    optional    integer    body    **参数解释：**
    触发自动扩容阈值，只支持输入80、85和90。默认阈值为90，即当已使用存储空间达到总存储空间的90%时就会触发扩容。集群实例的自动扩容阈值指的是每个shard。
    **约束限制：**
    只支持输入80、85和90。
    **取值范围：**
    80、85和90
    **默认取值：**
    90。
  --switch_option
    optional    string    body    **参数解释：**
    自动扩容开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - on:开启磁盘自动扩容策略。
    - off: 关闭磁盘自动扩容策略。
    **默认取值：**
    on。
```

## 请求示例

1. 执行 `hcloud DDS SetAutoEnlargePolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS SetAutoEnlargePolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policies": [
      {
        "instance_id": "value",
        "size": 1,
        "step": 1,
        "threshold": 1
      }
    ],
    "switch_option": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS SetAutoEnlargePolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
