# ShowAutoNodeExpansionPolicy

查询节点自动扩容策略。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/node-auto-expansion-policy`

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
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowAutoNodeExpansionPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_option
    boolean    **参数解释：**
    节点扩容是否开启。
    **约束限制：**
    不涉及。
    **取值范围：**
      true为开启。
      false为关闭。
    **默认取值：**
    不涉及。
  overload_node_threshold
    integer    **参数解释：**
    超负载节点比例。当大等于overload_node_threshold%的节点，节点内存使用率或cpu使用率满足条件时，触发自动扩容节点。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的正整数。
    **默认取值：**
    不涉及。
  cpu_threshold
    integer    **参数解释：**
    触发节点自动扩容的CPU使用率。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的正整数。
    **默认取值：**
    不涉及。
  mem_threshold
    integer    **参数解释：**
    触发节点自动扩容的内存使用率。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100的正整数。
    **默认取值：**
    不涉及。
  step
    integer    **参数解释：**
    每次扩容的节点个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    大等于1的正整数，最大不超过可扩容的节点上限。
    **默认取值：**
    不涉及。
  node_limit
    integer    **参数解释：**
    自动扩容所能达到的节点上限。
    **约束限制：**
    不涉及。
    **取值范围：**
    大等于1的正整数，最大不超过当前实例可扩容的节点上限。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cpu_threshold": 0,
  "mem_threshold": 0,
  "node_limit": 0,
  "overload_node_threshold": 0,
  "step": 0,
  "switch_option": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
