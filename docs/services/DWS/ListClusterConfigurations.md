# ListClusterConfigurations

查询集群所关联的参数组。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/configurations`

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
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterConfigurations --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].id
    string    **参数解释**：
    参数组ID。
    **取值范围**：
    不涉及。
  configurations.[N].name
    string    **参数解释**：
    参数组名称。
    **取值范围**：
    不涉及。
  configurations.[N].type
    string    **参数解释**：
    参数组类型。
    **取值范围**：
    当前只有hiddenParameterGroup、securityParameterGroup两个参数组有效，其他参数组仅显示但无法通过外部接口去修改。
    - hiddenParameterGroup：隐藏参数组，对应参数修改页面的参数组。
    - securityParameterGroup：安全设置参数组。
    - parameterGroup：guc参数组。
    - GUCConfig：GUC配置参数组。
    - OBSConfig：OBS配置参数组。
  configurations.[N].status
    string    **参数解释**：
    集群参数状态。
    **取值范围**：
    - In-Sync：已同步。
    - Applying：应用中。
    - Pending-Reboot：需重启生效。
    - Sync-Failure：应用失败。
  configurations.[N].fail_reason
    string    **参数解释**：
    参数应用失败原因。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "fail_reason": "null",
      "id": "509be37f-5420-40fb-89c2-0c5c9b8c90f6",
      "name": "defaultGUCConfig",
      "status": "In-Sync",
      "type": "GUCConfig"
    },
    {
      "fail_reason": "null",
      "id": "3f62172a-8258-46a3-a761-e691265d6689",
      "name": "parameterGroupFor_3bc94408-265d-4076-8c6d-cc35ebc2c747",
      "status": "In-Sync",
      "type": "hiddenParameterGroup"
    },
    {
      "fail_reason": "null",
      "id": "93cb2c86-a598-48ca-8c2c-0389f4b78511",
      "name": "defaultOBSConfig",
      "status": "In-Sync",
      "type": "OBSConfig"
    },
    {
      "fail_reason": "null",
      "id": "3f377a36-1fa2-48fe-a1fa-a8801dae01ed",
      "name": "Default-Parameter-Template-DWS-8_2_0",
      "status": "In-Sync",
      "type": "parameterGroup"
    },
    {
      "fail_reason": "null",
      "id": "d8f9ec5a-8235-4000-9433-187409738e8b",
      "name": "security-paragroup-dws",
      "status": "In-Sync",
      "type": "securityParameterGroup"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
