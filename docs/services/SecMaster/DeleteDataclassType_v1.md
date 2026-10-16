# DeleteDataclassType

删除数据类类型

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_id
    required    string    path    数据类的唯一ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --ids.[N]
    required    array<string>    body    删除ids
  --is_delete
    required    boolean    body    是否删除，true删除，false不删除
```

## 请求示例

1. 执行 `hcloud SecMaster DeleteDataclassType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster DeleteDataclassType/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "is_delete": true
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster DeleteDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].type
    string    关联资源类型,DPE,ALERT_RULE,DATAOBJECT
  [N].count
    integer    关联数
  [N].detail_url
    string    关联资源链接
  [N].data.[N].name
    string    关联项名称
  [N].data.[N].id
    string    关联项id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "count": 1,
    "data": [
      {
        "id": "3434345456wdg243adfg3w4rts",
        "name": "name"
      }
    ],
    "detail_url": "",
    "type": "DPE"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
