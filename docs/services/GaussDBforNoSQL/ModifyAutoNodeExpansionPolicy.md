# ModifyAutoNodeExpansionPolicy

设置节点自动扩容策略。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/node-auto-expansion-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    语言。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --switch_option
    required    boolean    body    **参数解释：**
    节点扩容是否开启。
    **约束限制：**
    不涉及。
    **取值范围：**
      true为开启。
      false为关闭。
    **默认取值：**
    不涉及。
  --cpu_threshold
    optional    integer    body    **参数解释：**
    触发节点自动扩容的CPU使用率。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的正整数
    **默认取值：**
    默认为80。
  --mem_threshold
    optional    integer    body    **参数解释：**
    触发节点自动扩容的内存使用率。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的数字
    **默认取值：**
    默认为80。
  --node_limit
    optional    integer    body    **参数解释：**
    自动扩容所能达到的节点上限。
    **约束限制：**
    不涉及。
    **取值范围：**
    大等于1的正整数，最大不超过当前实例可扩容的节点上限。
    **默认取值：**
    默认为当前实例可扩容的节点上限。
  --overload_node_threshold
    optional    integer    body    **参数解释：**
    超负载节点比例。如当前实例3个节点，需要当2个节点满足阈值时触发扩容，因2÷3≈67%，可设置为67（向上取整）
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的正整数。
    **默认取值：**
    不涉及。
  --step
    optional    integer    body    **参数解释：**
    每次扩容的节点个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    大等于1的正整数，最大不超过可扩容的节点上限。
    **默认取值：**
    默认为3。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cpu_threshold": 1,
    "mem_threshold": 1,
    "node_limit": 1,
    "overload_node_threshold": 1,
    "step": 1,
    "switch_option": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ModifyAutoNodeExpansionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
