# BatchDeleteTags

为指定实例批量删除标签。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --resource_id
    required    string    path    资源ID，即DRS任务ID。
  --resource_type
    required    string    path    资源类型。
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    - subscription：数据订阅
    - backupMigration：备份迁移
    - replay：录制回放
  --tags.[N].key
    required    string    body    **参数解释**：
    
    标签键。
    
    **约束限制**：
    
    - 长度为1-128个unicode字符。
    - 可以包含任何语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --tags.[N].value
    optional    string    body    **参数解释**：
    
    标签值，删除标签时非必填。
    
    **约束限制**：
    
    - 最大长度255个unicode字符。
    - 可以包含任何语种字母、数字、空格和_.:=+-@。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchDeleteTags/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchDeleteTags/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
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
hcloud DRS BatchDeleteTags/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
