# BatchCreateTag

为指定实例批量添加或删除标签

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。
  --resource_type
    required    string    path    **参数解释：**
    资源的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DNS-public_zone：公网域名
    - DNS-private_zone：内网域名
    - DNS-public_recordset：公网记录集
    - DNS-private_recordset：内网记录集
    - DNS-ptr_record：反向解析
    
    **默认取值：**
    不涉及。
  --action
    required    string    body    操作标识（区分大小写）：create（创建）、delete（删除）。
  --tags.[N].key
    required    string    body    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
```

## 请求示例

1. 执行 `hcloud DNS BatchCreateTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchCreateTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DNS BatchCreateTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
