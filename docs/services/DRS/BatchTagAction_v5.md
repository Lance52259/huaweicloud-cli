# BatchTagAction

批量添加删除资源标签。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{resource_type}}/{{job_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --resource_type
    required    string    path    资源类型。
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    - subscription：数据订阅
    - backupMigration：备份迁移
    - replay：仿真回放
  --action
    required    string    body    操作标识（区分大小写）：
    - 创建时为“create”
    - 删除时为“delete”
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

1. 执行 `hcloud DRS BatchTagAction/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchTagAction/v5 --skeleton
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
    "job_id": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DRS BatchTagAction/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
