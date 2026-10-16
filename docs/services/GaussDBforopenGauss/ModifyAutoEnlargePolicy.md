# ModifyAutoEnlargePolicy

修改磁盘自动扩容策略。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-enlarge-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit_volume_size
    optional    integer    body    **参数解释**:
    存储自动扩容上限。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --step_percent
    optional    integer    body    **参数解释**:
    扩容步长，百分比扩容方式。
    **约束限制**:
    不能小于1。
    **取值范围**:
    不涉及。
    **默认取值**:
    20。
  --step_size
    optional    integer    body    **参数解释**:
    扩容步长，固定大小扩容方式。
    **约束限制**:
    40的倍数。
    **取值范围**:
    不涉及。
    **默认取值**:
    40。
  --switch_option
    optional    boolean    body    **参数解释**:
    磁盘自动扩容开关。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：开启磁盘自动扩容。
    - false：关闭磁盘自动扩容。
    
    **默认取值**:
    不涉及。
  --trigger_available_percent
    optional    integer    body    **参数解释**:
    可用存储空间率。
    **约束限制**:
    不涉及。
    **取值范围**:
    0-100。
    **默认取值**:
    20。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit_volume_size": 1,
    "step_percent": 1,
    "step_size": 1,
    "switch_option": true,
    "trigger_available_percent": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
