# ExecuteClusterUpgradeAction

下发集群升级相关操作。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --action
    required    string    body    **参数解释**：
    当前集群要做的操作。
    **约束限制**：
    不涉及。
    **取值范围**：
    - update: 下发升级
    - rollback: 下发回滚
    - commit: 下发提交集群
    - retry: 下发重试
    
    **默认取值**：
    不涉及。
  --item_id
    required    string    body    **参数解释**：
    升级项ID。
    **约束限制**：
    填写的升级项ID应属于当前集群。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ExecuteClusterUpgradeAction --cli-profile=profileName --project_id=value --cluster_id=value --action=value --item_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    集群升级任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "2c90807d89a6f9540189a9bef01f042b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
