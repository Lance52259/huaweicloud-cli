# UpdateRepoRolesPrivilege

根据角色ID更新指定角色的权限，如创建仓库、编辑仓库、上传、下载、导入和导出等权限，实现权限的集中管理和自动化分配。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`PUT /cloudartifact/v5/repositories/{{role_id}}/privileges`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --role_id
    required    string    path    **参数解释**:
    角色id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --privileges.[N].area_service_id
    required    string    body    **参数解释**:
    地域服务id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --privileges.[N].granted_object_path
    required    string    body    **参数解释**:
    授权对象路径。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --privileges.[N].granted_object_type_id
    required    string    body    **参数解释**:
    授权对象id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --privileges.[N].operations
    required    string    body    **参数解释**:
    操作权限，多个权限以英文逗号隔开。
    **约束限制**:
    不涉及。
    **取值范围**:
    可选值：createrepository,editrepository,restore,deleterepository,physicdelete,restoreall,clearall,deleteorredeploy,downloadorview,import,upload,export。
    **默认取值**:
    无。
  --privileges.[N].project_id
    required    string    body    **参数解释**:
    项目ID，可以从调用API处获取，也可以从控制台获取。获取方式请参考[获取项目ID](CloudArtifact_api_0015.xml)。
    **约束限制**:
    只能由英文字母、数字组成，且长度为32个字符。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --privileges.[N].role_id
    required    string    body    **参数解释**:
    角色id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "privileges": [
      {
        "area_service_id": "value",
        "granted_object_path": "value",
        "granted_object_type_id": "value",
        "operations": "value",
        "project_id": "value",
        "role_id": "value"
      }
    ]
  },
  "path": {
    "role_id": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact UpdateRepoRolesPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.[N].role_id
    string    **参数解释**:
    角色id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].role_name
    string    **参数解释**:
    角色名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].role_chinese_name
    string    **参数解释**:
    角色中文名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].project_id
    string    **参数解释**:
    项目id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].area_service_id
    string    **参数解释**:
    地域服务id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].granted_object_path
    string    **参数解释**:
    授权对象路径。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].granted_object_type_id
    string    **参数解释**:
    授权对象id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].operations
    string    **参数解释**:
    操作权限，多个权限以英文逗号隔开。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  result.[N].operations_index.[N]
    array<integer>    **参数解释**:
    操作权限索引。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "area_service_id": "string",
      "granted_object_path": "string",
      "granted_object_type_id": "string",
      "operations": "createrepository",
      "operations_index": [
        0
      ],
      "project_id": "string",
      "role_chinese_name": "string",
      "role_id": "string",
      "role_name": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
