# DeleteTag

删除标签

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/cfw-cfw/{{fw_instance_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --tags.[N].key
    optional    string    body    **参数解释**：
    标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --tags.[N].update_time
    optional    string    body    **参数解释**：
    标签更新时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --tags.[N].value
    optional    string    body    **参数解释**：
    标签值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW DeleteTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW DeleteTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "update_time": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW DeleteTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
