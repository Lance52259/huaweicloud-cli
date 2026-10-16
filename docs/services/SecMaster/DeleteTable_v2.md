# DeleteTable

删除表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster DeleteTable/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_id
    string    表ID
  process_status
    string    **参数解释**:
    处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - DELETING 删除中
    - TRUNCATING 清空中
    - UPGRADING   升级中      
    - CREATE_FAILED 创建失败
    - UPDATE_FAILED 更新失败
    - DELETE_FAILED 删除失败
    - TRUNCATE_FAILED 清空失败
    - UPGRADE_FAILED 升级失败      
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - TRUNCATING
    - UPGRADING      
    - CREATE_FAILED
    - UPDATE_FAILED
    - DELETE_FAILED
    - TRUNCATE_FAILED
    - UPGRADE_FAILED
    
    **默认值**
    不涉及
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
