# ListProjectRolePermissions

查看项目的角色权限设置，包含上传下载、创建文件夹、清空或者还原回收站和更改软件包状态等设置。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/project-role/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    **参数解释**：
    项目ID，对应"需求管理 CodeArts Req"项目唯一标识，私有依赖库首页地址栏url https://{host}/cloudartifact/project/{project_id}/repository中project_id变量的值。
    **约束限制**：
    字符串长度32。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListProjectRolePermissions --cli-profile=profileName --project_id=value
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
  result.[N].id
    string    **参数解释**:
    ID。
    **取值范围**:
    不涉及。
  result.[N].role_id
    integer    **参数解释**:
    角色ID。
    **取值范围**:
    不涉及。
  result.[N].devuc_role_id
    string    **参数解释**:
    DEVUC角色ID。
    **取值范围**:
    不涉及。
  result.[N].project_id
    string    **参数解释**:
    项目ID。
    **取值范围**:
    不涉及。
  result.[N].is_permission_config
    boolean    **参数解释**:
    是否具有权限配置能力。
    **取值范围**:
    - true：能够配置权限。
    - false：不能配置权限。
  result.[N].is_change_pkg_status
    boolean    **参数解释**:
    能否更改软件包状态。
    **取值范围**:
    - true：能够更改软件包状态。
    - false：不能更改软件包状态。
  result.[N].is_upload
    boolean    **参数解释**:
    能否进行上传。
    **取值范围**:
    - true：能够进行上传。
    - false：不能上传。
  result.[N].is_delete_restore_test_pkg
    boolean    **参数解释**:
    能否删除和还原测试状态的软件包。
    **取值范围**:
    - true：能够删除和还原测试状态的软件包。
    - false：不能删除和还原测试状态的软件包。
  result.[N].is_delete_restore_prod_pkg
    boolean    **参数解释**:
    能否删除和还原生产状态的软件包。
    **取值范围**:
    - true：能够删除和还原生产状态的软件包。
    - false：不能删除和还原生产状态的软件包。
  result.[N].is_edit_test_pkg
    boolean    **参数解释**:
    能否编辑测试状态的软件包。
    **取值范围**:
    - true：能够编辑测试状态的软件包。
    - false：不能编辑测试状态的软件包。
  result.[N].is_mkdir
    boolean    **参数解释**:
    能否创建文件夹。
    **取值范围**:
    - true：能够创建目录。
    - false：不能创建目录。
  result.[N].is_download
    boolean    **参数解释**:
    能否进行下载。
    **取值范围**:
    - true：能够下载。
    - false：不能下载。
  result.[N].is_restore_all
    boolean    **参数解释**:
    能否还原回收站。
    **取值范围**:
    - true：能够在回收站还原所有。
    - false：不能在回收站还原所有。
  result.[N].is_empty
    boolean    **参数解释**:
    能否清空回收站。
    **取值范围**:
    - true：能够清空回收站。
    - false：不能清空回收站。
  result.[N].create_time
    integer    **参数解释**:
    创建时间。
    **取值范围**:
    不涉及。
  result.[N].update_time
    integer    **参数解释**:
    更新时间。
    **取值范围**:
    不涉及。
  result.[N].migrated_630
    integer    **参数解释**:
    权限迁移状态。
    **取值范围**:
    不涉及。
  result.[N].region
    string    **参数解释**:
    区域。
    **取值范围**:
    不涉及。
  result.[N].user_id
    string    **参数解释**:
    用户id。
    **取值范围**:
    不涉及。
  result.[N].roles
    string    **参数解释**:
    角色。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "create_time": 0,
      "devuc_role_id": "string",
      "id": "string",
      "is_change_pkg_status": true,
      "is_delete_restore_prod_pkg": true,
      "is_delete_restore_test_pkg": true,
      "is_download": true,
      "is_edit_test_pkg": true,
      "is_empty": true,
      "is_mkdir": true,
      "is_permission_config": true,
      "is_restore_all": true,
      "is_upload": true,
      "migrated_630": 0,
      "project_id": "string",
      "region": "string",
      "role_id": 0,
      "roles": "string",
      "update_time": 0,
      "user_id": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
